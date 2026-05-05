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
