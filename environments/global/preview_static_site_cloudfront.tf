module "preview_static_site" {
  source = "../../modules/static_site_cloudfront"

  project_name = var.project_name
  environment  = "preview"
  # All PRs will be under preview.bearlyawake.io
  root_domain_name = var.root_domain_name
  # This will become *.preview.bearlyawake.io
  subdomain = "*.preview"

  bucket_name                 = aws_s3_bucket.preview_web_app.bucket
  bucket_arn                  = aws_s3_bucket.preview_web_app.arn
  bucket_regional_domain_name = aws_s3_bucket.preview_web_app.bucket_regional_domain_name

  acm_certificate_arn = aws_acm_certificate_validation.site_cert.certificate_arn
}
