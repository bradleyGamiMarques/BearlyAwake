locals {
  name_prefix = "${var.environment_name}-bearlyawake"

  api_domain_name = "${var.api_subdomain}.${var.root_domain_name}"

  # Map of API Gateway path part → operation_name (camelCase) for the eight
  # auth routes. for_each over a map keys each resource by the path part
  # (e.g. auth_route["sign-up"]) so adding or removing routes only touches
  # the affected entries. The map values become aws_api_gateway_method's
  # operation_name, which surfaces as the OpenAPI operationId — useful in
  # CloudWatch metric dimensions and ready for future SDK/OpenAPI exports.
  auth_routes = {
    "resend-confirmation" = "resendConfirmation"
    "sign-in"             = "signIn"
    "forgot-password"     = "forgotPassword"
    "reset-password"      = "resetPassword"
    "refresh"             = "refresh"
    "sign-out"            = "signOut"
  }

  cognito_actions = {
    "sign_up"             = "cognito-idp:SignUp"
    "confirm_sign_up"     = "cognito-idp:ConfirmSignUp"
    "resend_confirmation" = "cognito-idp:ResendConfirmationCode"
    "sign_in"             = "cognito-idp:AdminInitiateAuth"
    "auto_sign_in"        = "cognito-idp:AdminInitiateAuth"
    "refresh"             = "cognito-idp:AdminInitiateAuth"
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
