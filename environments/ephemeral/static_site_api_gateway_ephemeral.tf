module "static_site_api_gateway_ephemeral" {
  source = "../../modules/static_site_api_gateway"

  api_gateway_name = local.api_gateway_name
  stage_name       = "api"
  region           = "us-west-1"
  routes           = local.api_routes
  tags = {
    ManagedBy   = "terraform"
    Environment = "ephemeral"
    Purpose     = "API Gateway for ephemeral environment"
  }

  log_retention_in_days = 7
}
