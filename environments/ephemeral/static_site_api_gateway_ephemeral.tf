module "static_site_api_gateway_ephemeral" {
  source = "../../modules/static_site_api_gateway"

  api_gateway_name = local.api_gateway_name
  region           = "us-west-1"
  tags             = local.tags
}
