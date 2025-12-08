output "apigw_cloudwatch_logs_role_arn" {
  description = "IAM role ARN used by API Gateway at the account level for CloudWatch logs"
  value       = aws_iam_role.apigw_cloudwatch_logs.arn
}
output "assume_role_with_web_identity_policy_document_json" {
  description = "Trust policy JSON for the GitHub OIDC"
  value       = module.assume_role_with_web_identity_policy_document.json
}

output "aws_acm_certificate_validation_site_cert_certificate_arn" {
  description = "ARN for aws_acm_certificate_validation"
  value       = aws_acm_certificate.site_cert.arn
}

output "aws_iam_openid_connect_provider_github_arn" {
  value       = aws_iam_openid_connect_provider.github.arn
  description = "ARN of the openid connect provider"
}

output "ephemeral_web_app_oac_id" {
  description = "ID of the shared OAC for ephemeral preview distributions"
  value       = aws_cloudfront_origin_access_control.ephemeral_web_app.id
}

output "hosted_zone_id" {
  description = "Route 53 hosted zone ID for the root domain."
  value       = data.aws_route53_zone.primary.zone_id
}

output "root_domain_name" {
  description = "The global root domain name for all environments"
  value       = var.root_domain_name
}

output "tf_state_bucket_name" {
  value       = local.tf_state_bucket_name
  description = "Name of the S3 bucket used for Terraform state"
}

output "wildcard_certificate_arn" {
  description = "ARN of the validated ACM certificate for bearlyawake.io and *.bearlyawake.io"
  value       = aws_acm_certificate_validation.site_cert.certificate_arn
}

