output "bucket_name" {
  description = "Name of the S3 bucket backing this ephemeral site's static assets"
  value       = aws_s3_bucket.web_app.bucket
}

output "preview_url" {
  description = "HTTPS URL for this ephemeral environment"
  value       = "https://${local.fqdn}"
}
