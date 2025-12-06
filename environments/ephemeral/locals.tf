locals {
  api_gateway_name                      = "bearlyawake-${local.environment}-api"
  cloudfront_distribution_arn_ephemeral = "arn:aws:cloudfront::${data.aws_caller_identity.current.account_id}:distribution/${module.static_site_ephemeral.cloudfront_distribution_id}"
  environment                           = "ephemeral-${var.ephemeral_id}"
  fqdn                                  = "${local.subdomain}.${data.terraform_remote_state.global.outputs.root_domain_name}"
  hello_world_zip_path                  = "${path.root}/dist/lambda/hello-world/bootstrap.zip"
  subdomain                             = var.ephemeral_id
  tags = {
    Environment = "ephemeral"
    ManagedBy   = "terraform"
    Purpose     = "API Gateway for ephemeral environment"
  }
  webapp_bucket_name_ephemeral = "bearlyawake-webapp-ephemeral-${var.aws_region}"
}

