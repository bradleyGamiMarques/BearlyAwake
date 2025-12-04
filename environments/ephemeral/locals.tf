locals {
  subdomain                             = var.ephemeral_id
  fqdn                                  = "${local.subdomain}.${data.terraform_remote_state.global.outputs.root_domain_name}"
  environment                           = "ephemeral-${var.ephemeral_id}"
  api_gateway_name                      = "bearlyawake-${local.environment}-api"
  webapp_bucket_name_ephemeral          = "bearlyawake-webapp-ephemeral-${var.aws_region}"
  cloudfront_distribution_arn_ephemeral = "arn:aws:cloudfront::${data.aws_caller_identity.current.account_id}:distribution/${module.static_site_ephemeral.cloudfront_distribution_id}"
  tags = {
    ManagedBy   = "terraform"
    Environment = "ephemeral"
    Purpose     = "API Gateway for ephemeral environment"
  }

}

