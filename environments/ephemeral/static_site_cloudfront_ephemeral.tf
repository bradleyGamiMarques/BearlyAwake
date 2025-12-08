module "static_site_ephemeral" {
  source = "../../modules/static_site_cloudfront"

  project_name = var.project_name
  environment  = local.environment
  # All PRs will be under preview.bearlyawake.io
  root_domain_name = var.root_domain_name
  # This will become *.preview.bearlyawake.io
  subdomain = local.subdomain

  # Reuse the shared ephemeral origin access control
  create_origin_access_control = false
  origin_access_control_id     = data.terraform_remote_state.global.outputs.ephemeral_web_app_oac_id
  bucket_name                  = aws_s3_bucket.web_app_ephemeral.bucket
  bucket_arn                   = aws_s3_bucket.web_app_ephemeral.arn
  bucket_regional_domain_name  = aws_s3_bucket.web_app_ephemeral.bucket_regional_domain_name

  acm_certificate_arn = data.terraform_remote_state.global.outputs.aws_acm_certificate_validation_site_cert_certificate_arn

  api_enabled             = true
  api_execute_domain_name = module.static_site_api_gateway_ephemeral.api_execute_domain_name
  api_path_pattern        = "api/*"
}
