########################################
# Resources for /v1/hello
########################################

# /v1
resource "aws_api_gateway_resource" "v1" {
  rest_api_id = module.static_site_api_gateway_ephemeral.rest_api_id
  parent_id   = module.static_site_api_gateway_ephemeral.root_resource_id
  path_part   = "v1"
  region      = "us-west-1"
}

# /v1/hello
resource "aws_api_gateway_resource" "v1_hello" {
  rest_api_id = module.static_site_api_gateway_ephemeral.rest_api_id
  parent_id   = aws_api_gateway_resource.v1.id
  path_part   = "hello"
  region      = "us-west-1"
}

########################################
# Method & Integration for GET /v1/hello
########################################

resource "aws_api_gateway_method" "hello_get" {
  rest_api_id   = module.static_site_api_gateway_ephemeral.rest_api_id
  resource_id   = aws_api_gateway_resource.v1_hello.id
  http_method   = "GET"
  authorization = "NONE"
  region        = "us-west-1"
}

resource "aws_api_gateway_integration" "hello_get" {
  rest_api_id             = module.static_site_api_gateway_ephemeral.rest_api_id
  resource_id             = aws_api_gateway_resource.v1_hello.id
  http_method             = aws_api_gateway_method.hello_get.http_method
  region                  = "us-west-1"
  type                    = "AWS_PROXY"
  integration_http_method = "POST"
  uri                     = module.hello_world_lambda_ephemeral.invoke_arn
}

########################################
# Lambda permission for API Gateway
########################################

resource "aws_lambda_permission" "apigw_invoke_hello" {
  statement_id  = "AllowAPIGatewayInvokeHello"
  action        = "lambda:InvokeFunction"
  region        = "us-west-1"
  function_name = module.hello_world_lambda_ephemeral.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${module.static_site_api_gateway_ephemeral.execution_arn}/*/GET/v1/hello"
}

########################################
# Deployment + Stage
########################################

resource "aws_api_gateway_deployment" "ephemeral" {
  rest_api_id = module.static_site_api_gateway_ephemeral.rest_api_id
  region      = "us-west-1"
  depends_on = [
    aws_api_gateway_method.hello_get,
    aws_api_gateway_integration.hello_get,
  ]
}

resource "aws_api_gateway_stage" "ephemeral" {
  rest_api_id   = module.static_site_api_gateway_ephemeral.rest_api_id
  deployment_id = aws_api_gateway_deployment.ephemeral.id
  stage_name    = "api"
  region        = "us-west-1"
}

resource "aws_api_gateway_method_settings" "ephemeral_all" {
  rest_api_id = module.static_site_api_gateway_ephemeral.rest_api_id
  stage_name  = aws_api_gateway_stage.ephemeral.stage_name
  method_path = "*/*"
  region      = "us-west-1"
  settings {
    metrics_enabled    = true
    logging_level      = "INFO"
    data_trace_enabled = false
  }
}

