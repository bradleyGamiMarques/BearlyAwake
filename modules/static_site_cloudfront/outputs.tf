output "distribution_id" {
  description = "ID of the CloudFront distribution"
  value       = aws_cloudfront_distribution.web_app.id
}

output "distribution_domain_name" {
  description = "Domain name of the CloudFront distribution"
  value       = aws_cloudfront_distribution.web_app.domain_name
}

output "fqdn" {
  description = "Fully qualified domain name for this environment"
  value       = aws_route53_record.site_alias.fqdn
}

