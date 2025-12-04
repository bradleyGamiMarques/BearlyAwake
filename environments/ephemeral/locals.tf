locals {
  subdomain                             = var.ephemeral_id
  fqdn                                  = "${local.subdomain}.${data.terraform_remote_state.global.outputs.root_domain_name}"
  environment                           = "ephemeral-${var.ephemeral_id}"
  api_gateway_name                      = "bearlyawake-${local.environment}-api"
  webapp_bucket_name_ephemeral          = "bearlyawake-webapp-ephemeral-${var.aws_region}"
  cloudfront_distribution_arn_ephemeral = "arn:aws:cloudfront::${data.aws_caller_identity.current.account_id}:distribution/${module.static_site_ephemeral.cloudfront_distribution_id}"
  api_routes = {
    hello_v1 = {
      path = "v1/hello"
      methods = {
        GET = {
          integration_type     = "LAMBDA_PROXY"
          lambda_invoke_arn    = module.hello_world_lambda_ephemeral.arn
          lambda_function_name = module.hello_world_lambda_ephemeral.function_name
        }
      }
    }
  }
}

