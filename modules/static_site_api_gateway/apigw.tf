########################################
# REST API (no routes, no stage)
########################################

resource "aws_api_gateway_rest_api" "this" {
  name        = var.api_gateway_name
  description = "REST API for ${var.api_gateway_name}"
  region      = var.region
  endpoint_configuration {
    types = ["REGIONAL"]
  }

  tags = var.tags
}
