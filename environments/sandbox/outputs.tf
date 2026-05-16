output "cognito_user_pool_id" {
  description = "Cognito User Pool ID."
  value       = aws_cognito_user_pool.users.id
}

output "cognito_user_pool_arn" {
  description = "Cognito User Pool ARN."
  value       = aws_cognito_user_pool.users.arn
}

output "cognito_app_client_id" {
  description = "Cognito App Client ID used by the auth-api Lambda."
  value       = aws_cognito_user_pool_client.web.id
}

output "api_base_url" {
  description = "Public base URL for the auth API. Append /auth/<route> to call individual endpoints."
  value       = "https://${local.api_domain_name}/${var.api_base_path}"
}

output "auth_api_id" {
  description = "REST API ID for the auth API. Consumed by the Makefile's post-apply create-deployment step."
  value       = aws_api_gateway_rest_api.auth.id
}
