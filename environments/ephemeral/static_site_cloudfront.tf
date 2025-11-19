module "ephemeral_static_site" {
  source = "../../modules/static_site_cloudfront"

  project_name                = var.project_name
  environment                 = local.environment
  root_domain_name            = var.root_domain_name
  subdomain                   = local.subdomain
  bucket_name                 = aws_s3_bucket.web_app.bucket
  bucket_arn                  = aws_s3_bucket.web_app.arn
  bucket_regional_domain_name = aws_s3_bucket.web_app.bucket_regional_domain_name
  acm_certificate_arn         = var.acm_certificate_arn
}

