# Regional REST API v1
resource "aws_api_gateway_rest_api" "this" {
  name        = var.api_gateway_name
  description = "REST API for ${var.api_gateway_name}"

  endpoint_configuration {
    types = ["REGIONAL"]
  }
  region = var.region
  tags   = var.tags
}

#
# Route / path modeling
#

locals {
  # Normalize route definitions: trim leading/trailing slashes from paths
  route_defs = [
    for route_name, route in var.routes : {
      name    = route_name
      path    = trim(route.path, "/")
      methods = route.methods
    }
  ]

  # All unique cumulative path segments for all routes.
  # e.g. "users/{id}" -> ["users", "users/{id}"]
  #      "v1/hello"   -> ["v1", "v1/hello"]
  all_path_parts = distinct(flatten([
    for rd in local.route_defs : [
      for i in range(length(split(rd.path, "/"))) :
      join("/", slice(split(rd.path, "/"), 0, i + 1))
    ]
  ]))

  # For each full path, compute its parent path (if any)
  # "users"       -> parent_path = ""
  # "users/{id}"  -> parent_path = "users"
  # "v1"          -> parent_path = ""
  # "v1/hello"    -> parent_path = "v1"
  api_path_map = {
    for p in local.all_path_parts :
    p => {
      parent_path = length(split(p, "/")) == 1 ? "" : join("/", slice(split(p, "/"), 0, length(split(p, "/")) - 1))
    }
  }

  # Flatten routes + methods into a convenient list and carry all fields
  route_methods_list = flatten([
    for rd in local.route_defs : [
      for method_name, method in rd.methods : {
        id          = "${rd.name}:${upper(method_name)}"
        route_name  = rd.name
        path        = rd.path
        http_method = upper(method_name)

        # Backend selection
        integration_type     = method.integration_type
        lambda_invoke_arn    = method.lambda_invoke_arn
        lambda_function_name = method.lambda_function_name
        http_integration_uri = method.http_integration_uri
        vpc_link_id          = method.vpc_link_id

        # Method-level options
        authorization        = method.authorization
        api_key_required     = method.api_key_required
        authorizer_id        = method.authorizer_id
        authorization_scopes = method.authorization_scopes
        operation_name       = method.operation_name
        request_models       = method.request_models
        request_validator_id = method.request_validator_id
        request_parameters   = method.request_parameters
      }
    ]
  ])

  route_methods = {
    for rm in local.route_methods_list :
    rm.id => rm
  }

  # Only Lambda-backed methods need lambda:InvokeFunction permissions
  lambda_route_methods = {
    for k, v in local.route_methods : k => v
    if v.integration_type == "LAMBDA_PROXY"
  }
}

# One API Gateway resource per unique path (supports multi-segment + params)
resource "aws_api_gateway_resource" "path" {
  for_each    = local.api_path_map
  rest_api_id = aws_api_gateway_rest_api.this.id

  parent_id = each.value.parent_path == "" ? aws_api_gateway_rest_api.this.root_resource_id : aws_api_gateway_resource.path[each.value.parent_path].id

  # The last segment of the path becomes the path_part
  # e.g. "users/{id}" -> "{id}"
  path_part = element(reverse(split(each.key, "/")), 0)
}

# One method per (route, method) pair
resource "aws_api_gateway_method" "this" {
  for_each    = local.route_methods
  rest_api_id = aws_api_gateway_rest_api.this.id

  # Attach method to the leaf resource (e.g. "users/{id}")
  resource_id = aws_api_gateway_resource.path[each.value.path].id
  http_method = each.value.http_method

  authorization        = each.value.authorization
  api_key_required     = each.value.api_key_required
  authorizer_id        = each.value.authorizer_id
  authorization_scopes = each.value.authorization_scopes
  operation_name       = each.value.operation_name
  request_models       = each.value.request_models
  request_validator_id = each.value.request_validator_id
  request_parameters   = each.value.request_parameters
}

# Integration for each method: Lambda proxy or HTTP proxy
resource "aws_api_gateway_integration" "this" {
  for_each    = local.route_methods
  rest_api_id = aws_api_gateway_rest_api.this.id
  resource_id = aws_api_gateway_method.this[each.key].resource_id
  http_method = aws_api_gateway_method.this[each.key].http_method

  # Lambda: AWS_PROXY, HTTP backend: HTTP_PROXY
  type = each.value.integration_type == "HTTP_PROXY" ? "HTTP_PROXY" : "AWS_PROXY"

  # For Lambda proxy integrations, API Gateway calls Lambda via POST
  # For HTTP proxy integrations, use the same method as the client request
  integration_http_method = each.value.integration_type == "HTTP_PROXY" ? each.value.http_method : "POST"

  # Backend URI
  # - Lambda: lambda_invoke_arn
  # - HTTP:   http_integration_uri (e.g. http://alb-dns-name/path)
  uri = each.value.integration_type == "HTTP_PROXY" ? each.value.http_integration_uri : each.value.lambda_invoke_arn

  # For HTTP backends in a VPC, optionally use VPC_LINK
  connection_type = each.value.integration_type == "HTTP_PROXY" && try(each.value.vpc_link_id, "") != "" ? "VPC_LINK" : null
  connection_id   = each.value.integration_type == "HTTP_PROXY" && try(each.value.vpc_link_id, "") != "" ? each.value.vpc_link_id : null
}

# Allow API Gateway to invoke the Lambda for each Lambda-backed method
resource "aws_lambda_permission" "apigw" {
  for_each      = local.lambda_route_methods
  statement_id  = "AllowExecutionFromAPIGateway-${each.value.id}"
  action        = "lambda:InvokeFunction"
  function_name = each.value.lambda_function_name
  principal     = "apigateway.amazonaws.com"

  # e.g. arn:aws:execute-api:region:acct:api-id/*/GET/users/{id}
  source_arn = "${aws_api_gateway_rest_api.this.execution_arn}/*/${each.value.http_method}/${each.value.path}"
}

# Deployment – ties together resources/methods/integrations
resource "aws_api_gateway_deployment" "this" {
  rest_api_id = aws_api_gateway_rest_api.this.id

  # Trigger new deployments when routes/methods/integrations change
  triggers = {
    redeployment = sha1(jsonencode({
      resources = keys(aws_api_gateway_resource.path)
      methods = [
        for k, v in aws_api_gateway_method.this : {
          id          = k
          http_method = v.http_method
          resource_id = v.resource_id
        }
      ]
      integrations = [
        for k, v in aws_api_gateway_integration.this : {
          id              = k
          http_method     = v.http_method
          resource_id     = v.resource_id
          type            = v.type
          uri             = v.uri
          connection_type = v.connection_type
        }
      ]
    }))
  }

  lifecycle {
    create_before_destroy = true
  }

  depends_on = [
    aws_api_gateway_integration.this,
  ]
}

# Execution log group (API Gateway execution logs)
resource "aws_cloudwatch_log_group" "execution" {
  name              = "API-Gateway-Execution-Logs_${aws_api_gateway_rest_api.this.id}/${var.stage_name}"
  retention_in_days = var.log_retention_in_days
}

# Access log group (structured JSON access logs)
resource "aws_cloudwatch_log_group" "access" {
  name              = "/aws/apigateway/${var.api_gateway_name}-${var.stage_name}-access"
  retention_in_days = var.log_retention_in_days
}

# Stage (e.g. /api)
resource "aws_api_gateway_stage" "this" {
  rest_api_id   = aws_api_gateway_rest_api.this.id
  deployment_id = aws_api_gateway_deployment.this.id
  stage_name    = var.stage_name

  access_log_settings {
    destination_arn = aws_cloudwatch_log_group.access.arn
    format = jsonencode({
      requestId          = "$context.requestId"
      ip                 = "$context.identity.sourceIp"
      caller             = "$context.identity.caller"
      user               = "$context.identity.user"
      requestTime        = "$context.requestTime"
      httpMethod         = "$context.httpMethod"
      resourcePath       = "$context.resourcePath"
      status             = "$context.status"
      protocol           = "$context.protocol"
      responseLength     = "$context.responseLength"
      integrationLatency = "$context.integrationLatency"
      userAgent          = "$context.identity.userAgent"
    })
  }

  tags = var.tags

  depends_on = [
    aws_cloudwatch_log_group.execution,
    aws_cloudwatch_log_group.access,
  ]
}

# Turn on metrics + execution logging for all methods
resource "aws_api_gateway_method_settings" "all" {
  rest_api_id = aws_api_gateway_stage.this.rest_api_id
  stage_name  = aws_api_gateway_stage.this.stage_name
  method_path = "*/*"

  settings {
    metrics_enabled    = true
    logging_level      = "INFO"
    data_trace_enabled = false
  }
}

