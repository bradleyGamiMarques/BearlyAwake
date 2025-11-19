output "bucket_name" {
  value = aws_s3_bucket.web_app.id
}

output "cloudfront_domain_name" {
  value = aws_cloudfront_distribution.web_app.domain_name
}

output "site_domain_name" {
  value = aws_route53_record.site_alias.fqdn
}

