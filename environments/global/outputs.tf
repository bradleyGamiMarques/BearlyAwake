output "wildcard_certificate_arn" {
  description = "ARN of the validated ACM certificate for bearlyawake.io and *.bearlyawake.io"
  value       = aws_acm_certificate_validation.site_cert.certificate_arn
}

output "root_domain_name" {
  description = "The global root domain name for all environments"
  value       = var.root_domain_name
}

output "hosted_zone_id" {
  description = "Route 53 hosted zone ID for the root domain."
  value       = data.aws_route53_zone.primary.zone_id
}

output "tf_state_bucket_name" {
  value       = local.tf_state_bucket_name
  description = "Name of the S3 bucket used for Terraform state"
}

output "aws_iam_openid_connect_provider_github_arn" {
  value       = aws_iam_openid_connect_provider.github.arn
  description = "ARN of the openid connect provider"
}
