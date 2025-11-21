output "bucket_name" {
  value = aws_s3_bucket.web_app.id
}

output "cloudfront_domain_name" {
  value = module.dev_static_site.distribution_domain_name
}

output "dev_cloudfront_distribution_id" {
  description = "CloudFront distribution ID for the dev web app"
  value       = module.dev_static_site.cloudfront_distribution_id
}

output "site_domain_name" {
  value = module.dev_static_site.fqdn
}
