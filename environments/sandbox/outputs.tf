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

output "web_url" {
  description = "Public URL of the web app."
  value       = "https://${local.web_domain_name}"
}

output "web_alb_dns_name" {
  description = "Internal ALB DNS name. CloudFront is the public entrypoint; this is for debugging only (and the ALB SG blocks non-CloudFront IPs)."
  value       = aws_lb.web.dns_name
}

output "web_cloudfront_distribution_id" {
  description = "CloudFront distribution ID. Use for cache invalidation: aws cloudfront create-invalidation --distribution-id <id> --paths '/*'"
  value       = aws_cloudfront_distribution.web.id
}

output "web_ecs_cluster_name" {
  description = "ECS cluster name for the web service. Used for aws ecs update-service when scaling tasks manually."
  value       = aws_ecs_cluster.main.name
}

output "web_ecs_service_name" {
  description = "ECS service name for the web service."
  value       = aws_ecs_service.web.name
}
