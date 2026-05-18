locals {
  name_prefix = "${var.environment_name}-bearlyawake"

  api_domain_name = "${var.api_subdomain}.${var.root_domain_name}"

  # Public hostname for the web app (CloudFront alias + Route53 record).
  web_domain_name = "${var.web_subdomain}.${var.root_domain_name}"

  # Friendly DNS pointing at the web ALB so CloudFront can validate the
  # origin cert hostname against the wildcard cert SAN.
  web_origin_domain_name = "origin.${var.web_subdomain}.${var.root_domain_name}"

  cognito_actions = {
    "sign_up"             = "cognito-idp:SignUp"
    "confirm_sign_up"     = "cognito-idp:ConfirmSignUp"
    "resend_confirmation" = "cognito-idp:ResendConfirmationCode"
    "sign_in"             = "cognito-idp:InitiateAuth"
    "auto_sign_in"        = "cognito-idp:AdminInitiateAuth"
    "refresh"             = "cognito-idp:InitiateAuth"
    "forgot_password"     = "cognito-idp:ForgotPassword"
    "reset_password"      = "cognito-idp:ConfirmForgotPassword"
    "sign_out"            = "cognito-idp:RevokeToken"
  }
  common_tags = {
    ManagedBy   = "terraform"
    Environment = var.environment_name
    Project     = var.project_name
  }
}
