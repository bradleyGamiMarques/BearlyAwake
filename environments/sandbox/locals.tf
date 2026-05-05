locals {
  name_prefix = "bearlyawake-${var.environment_name}"

  api_domain_name = "${var.api_subdomain}.${var.root_domain_name}"

  # Map of API Gateway path part → operation_name (camelCase) for the eight
  # auth routes. for_each over a map keys each resource by the path part
  # (e.g. auth_route["sign-up"]) so adding or removing routes only touches
  # the affected entries. The map values become aws_api_gateway_method's
  # operation_name, which surfaces as the OpenAPI operationId — useful in
  # CloudWatch metric dimensions and ready for future SDK/OpenAPI exports.
  auth_routes = {
    "sign-up"             = "signUp"
    "confirm-sign-up"     = "confirmSignUp"
    "resend-confirmation" = "resendConfirmation"
    "sign-in"             = "signIn"
    "forgot-password"     = "forgotPassword"
    "reset-password"      = "resetPassword"
    "refresh"             = "refresh"
    "sign-out"            = "signOut"
  }

  common_tags = {
    ManagedBy   = "terraform"
    Environment = var.environment_name
    Project     = var.project_name
  }
}
