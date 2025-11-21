output "cloudfront_distribution_id" {
  description = "ID of the CloudFront distribution (e.g. E123ABC456)"
  value       = aws_cloudfront_distribution.web_app.id
}

output "cloudfront_distribution_arn" {
  description = "ARN of the CloudFront distribution"
  value       = aws_cloudfront_distribution.web_app.arn
}

output "distribution_domain_name" {
  description = "Domain name of the CloudFront distribution"
  value       = aws_cloudfront_distribution.web_app.domain_name
}

output "fqdn" {
  description = "Fully qualified domain name for this environment"
  value       = aws_route53_record.site_alias.fqdn
}

