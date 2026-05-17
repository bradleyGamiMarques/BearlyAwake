resource "aws_cognito_user_pool" "users" {
  name = "${local.name_prefix}-user-pool"

  # Essentials covers password history, TOTP MFA, and email MFA.
  # Upgrade to PLUS later if threat protection / compromised-credentials check is needed.
  user_pool_tier = "ESSENTIALS"

  # TODO: switch to alias_attributes = ["email", "preferred_username"] so users
  # can sign in with either an email or a chosen username. Requires UI changes
  # (collect preferred_username on sign-up, accept either on sign-in) and a
  # User Pool recreation (this attribute is ForceNew). Cut over before real users exist.
  username_attributes      = ["email"]
  auto_verified_attributes = ["email"]

  # Email-as-username should be case-insensitive so user@x.com and USER@x.com
  # are the same account. WARNING: this setting is ForceNew and immutable
  # after pool creation — getting it right now matters.
  username_configuration {
    case_sensitive = false
  }

  # Allowed first-auth factors for the USER_AUTH flow.
  #
  # PASSWORD covers normal sign-in (the regular sign-in form). EMAIL_OTP
  # is here exclusively to enable the post-sign-up auto-sign-in chain:
  # SignUp → ConfirmSignUp → InitiateAuth(USER_AUTH, Session). Cognito
  # treats the just-verified OTP from ConfirmSignUp as the first-auth
  # factor in that chain, so EMAIL_OTP has to be allowed for it to work.
  # The web app does NOT offer EMAIL_OTP as a user-facing sign-in option;
  # the regular sign-in form only collects email + password and hits the
  # ADMIN_USER_PASSWORD_AUTH flow.
  #
  # Add "WEB_AUTHN" here when passkey enrollment UI ships; add "SMS_OTP"
  # if SMS-based factors are ever introduced.
  sign_in_policy {
    allowed_first_auth_factors = ["PASSWORD", "EMAIL_OTP"]
  }

  # Optional MFA: users may enroll TOTP and/or email codes. Sign-in responses
  # can return a ChallengeName (SOFTWARE_TOKEN_MFA or EMAIL_OTP) once a user
  # enrolls — the Lambda must relay that to the UI. Until the MFA UI ships,
  # users who don't enroll get the regular sign-in flow. Device tracking
  # (device_configuration) is intentionally deferred to the MFA UI follow-up.
  mfa_configuration = "OPTIONAL"

  software_token_mfa_configuration {
    enabled = true
  }

  # Email MFA stays off: Cognito refuses EmailMfaConfiguration unless the pool
  # has a non-email recovery mechanism (verified_phone_number specifically —
  # admin_only doesn't satisfy the validator). Revisit once SMS is provisioned.
  # email_mfa_configuration {
  #   subject = "Your BearlyAwake sign-in code"
  #   message = "Your sign-in code is {####}"
  # }

  password_policy {
    minimum_length                   = 8
    require_lowercase                = true
    require_uppercase                = true
    require_numbers                  = true
    require_symbols                  = true
    temporary_password_validity_days = 7
    password_history_size            = 24
  }

  schema {
    name                     = "email"
    attribute_data_type      = "String"
    required                 = true
    mutable                  = true
    developer_only_attribute = false

    string_attribute_constraints {
      min_length = 5
      max_length = 256
    }
  }

  account_recovery_setting {
    recovery_mechanism {
      name     = "verified_email"
      priority = 1
    }
  }

  # Cognito's default verification messages are unused — the Custom Message
  # Lambda below renders branded HTML for every email (sign-up, resend,
  # forgot-password, MFA challenge). These fields stay as a fallback for the
  # rare case where the trigger source isn't recognized and the Lambda passes through.
  verification_message_template {
    default_email_option = "CONFIRM_WITH_CODE"
    email_subject        = "Your BearlyAwake verification code"
    email_message        = "Your verification code is {####}"
  }

  # Render branded emails via the custom-message Lambda. Cognito calls this
  # trigger to let us customize email content; Cognito itself still sends
  # the email through SES (configured below). For full delegation of email
  # sending to our Lambda we'd use lambda_config.custom_email_sender instead,
  # but that requires KMS-decrypting the OTP and isn't needed while we're
  # happy with SES.
  lambda_config {
    custom_message = aws_lambda_function.custom_message.arn
  }

  # Send via SES (identity provisioned in environments/global) so emails
  # come from a branded address with DKIM/SPF, not Cognito's default sender.
  # AWS account is in SES sandbox until production-access is requested —
  # outbound mail only reaches verified recipients during testing.
  email_configuration {
    email_sending_account = "DEVELOPER"
    from_email_address    = "noreply@${var.root_domain_name}"
    source_arn            = data.aws_ses_domain_identity.bearlyawake.arn
  }

  deletion_protection = "INACTIVE"

  tags = local.common_tags
}

resource "aws_cognito_user_pool_client" "web" {
  name         = "${local.name_prefix}-web"
  user_pool_id = aws_cognito_user_pool.users.id

  # generate_secret is ForceNew: flipping it recreates the app client,
  # changes client_id, and kills every active session (all users logged
  # out on the next apply). The secret is consumed server-side only —
  # Lambdas read it from Secrets Manager (see secrets.tf) to derive
  # SECRET_HASH; the browser never sees it.
  generate_secret = true

  # ALLOW_USER_PASSWORD_AUTH unlocks the non-admin InitiateAuth call the
  # sign-in Lambda uses. Per-app-client flag — the admin variant
  # (ALLOW_ADMIN_USER_PASSWORD_AUTH) doesn't enable the non-admin flow.
  # ALLOW_ADMIN_USER_PASSWORD_AUTH stays until the monolith teardown
  # because handleRefresh on the monolith still uses AdminInitiateAuth.
  # ALLOW_USER_AUTH unlocks the choice-based USER_AUTH flow on this app
  # client. Used exclusively by the auto-sign-in Lambda
  # (InitiateAuth(AuthFlow=USER_AUTH, Session=…)) to convert the
  # post-ConfirmSignUp Session into tokens — see internal/autosignin.
  # Without it, that call fails with UnsupportedOperationException.
  explicit_auth_flows = [
    "ALLOW_ADMIN_USER_PASSWORD_AUTH",
    "ALLOW_USER_PASSWORD_AUTH",
    "ALLOW_REFRESH_TOKEN_AUTH",
    "ALLOW_USER_AUTH",
  ]

  prevent_user_existence_errors = "ENABLED"
  enable_token_revocation       = true

  access_token_validity  = 60
  id_token_validity      = 60
  refresh_token_validity = 30

  token_validity_units {
    access_token  = "minutes"
    id_token      = "minutes"
    refresh_token = "days"
  }

  auth_session_validity = 3
}
