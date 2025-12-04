module "static_site_dev" {
  source = "../../modules/static_site_cloudfront"

  # High-level config
  project_name = var.project_name
  environment  = "dev"

  # DNS
  root_domain_name = data.terraform_remote_state.global.outputs.root_domain_name # e.g. "bearlyawake.io"
  subdomain        = "dev"                                                       # dev.bearlyawake.io

  # S3 bucket (already defined in dev S3 config, e.g. s3.tf)
  bucket_name                 = aws_s3_bucket.web_app_dev.bucket
  bucket_arn                  = aws_s3_bucket.web_app_dev.arn
  bucket_regional_domain_name = aws_s3_bucket.web_app_dev.bucket_regional_domain_name

  # TLS
  acm_certificate_arn = data.terraform_remote_state.global.outputs.wildcard_certificate_arn
}

