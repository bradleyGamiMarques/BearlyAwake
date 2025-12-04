output "bucket_name" {
  value = aws_s3_bucket.web_app_dev.id
}

output "cloudfront_domain_name" {
  value = module.static_site_dev.distribution_domain_name
}

output "dev_cloudfront_distribution_id" {
  description = "CloudFront distribution ID for the dev web app"
  value       = module.static_site_dev.cloudfront_distribution_id
}

output "site_domain_name" {
  value = module.static_site_dev.fqdn
}
