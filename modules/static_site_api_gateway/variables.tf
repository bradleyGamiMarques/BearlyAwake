variable "api_gateway_name" {
  description = "Name of the API Gateway REST API"
  type        = string
}

variable "log_retention_in_days" {
  description = "Number of days to retain API Gateway logs in CloudWatch"
  type        = number
  default     = 7
}

variable "region" {
  description = "AWS Region to deploy the API Gateway into"
  type        = string
  default     = "us-east-1"
}

variable "routes" {
  description = <<DESC
Map of route definitions for this API.

  Key:   logical route name (used only as an identifier, not as the path)
  Value: object with:
    - path:    full API path relative to the stage (no leading slash), e.g.
               "hello", "v1/hello", "users/{id}"
    - methods: map of HTTP methods to backend + method-level options

Each method supports:

  # Backend selection
  integration_type      -> "LAMBDA_PROXY" (default) or "HTTP_PROXY"
  lambda_invoke_arn     -> required when integration_type == "LAMBDA_PROXY"
  lambda_function_name  -> required when integration_type == "LAMBDA_PROXY"
  http_integration_uri  -> required when integration_type == "HTTP_PROXY"
                           e.g. "http://internal-alb-123.us-west-1.elb.amazonaws.com/v1/reports/daily"
  vpc_link_id           -> optional; if set for HTTP_PROXY, integration uses VPC_LINK

  # aws_api_gateway_method fields
  authorization         -> NONE | CUSTOM | AWS_IAM | COGNITO_USER_POOLS (default: NONE)
  api_key_required      -> whether x-api-key is required (default: false)
  authorizer_id         -> ID of a CUSTOM/COGNITO authorizer
  authorization_scopes  -> list of scopes for COGNITO_USER_POOLS
  operation_name        -> SDK operation name
  request_models        -> map[content-type] = model name
  request_validator_id  -> ID of aws_api_gateway_request_validator
  request_parameters    -> map[param] = bool (true = required, false = optional)
                           e.g. "method.request.path.id" = true

Examples:

1) Public v1 hello route (Lambda, no auth):

routes = {
  hello_v1 = {
    path = "v1/hello"
    methods = {
      GET = {
        integration_type      = "LAMBDA_PROXY"
        lambda_invoke_arn     = aws_lambda_function.hello_v1.invoke_arn
        lambda_function_name  = aws_lambda_function.hello_v1.function_name
        # authorization, api_key_required, etc use defaults
      }
    }
  }
}

2) Same route but require API key:

routes = {
  hello_v1 = {
    path = "v1/hello"
    methods = {
      GET = {
        integration_type      = "LAMBDA_PROXY"
        lambda_invoke_arn     = aws_lambda_function.hello_v1.invoke_arn
        lambda_function_name  = aws_lambda_function.hello_v1.function_name
        authorization         = "NONE"
        api_key_required      = true
      }
    }
  }
}

3) Path param + IAM auth (GET /api/users/{id}):

routes = {
  get_user = {
    path = "users/{id}"
    methods = {
      GET = {
        integration_type      = "LAMBDA_PROXY"
        lambda_invoke_arn     = aws_lambda_function.get_user.invoke_arn
        lambda_function_name  = aws_lambda_function.get_user.function_name
        authorization         = "AWS_IAM"
        request_parameters    = {
          "method.request.path.id" = true
        }
      }
    }
  }
}

4) HTTP backend (non-serverless) via ALB + VPC Link:

routes = {
  daily_report = {
    path = "v1/reports/daily"
    methods = {
      GET = {
        integration_type      = "HTTP_PROXY"
        http_integration_uri  = "http://aws_lb.internal_app.dns_name/v1/reports/daily"
        vpc_link_id           = aws_api_gateway_vpc_link.app_vpc_link.id
        authorization         = "AWS_IAM"
        api_key_required      = true
      }
    }
  }
}
DESC

  type = map(object({
    path = string

    methods = map(object({
      # Backend selection
      integration_type     = optional(string, "LAMBDA_PROXY") # LAMBDA_PROXY or HTTP_PROXY
      lambda_invoke_arn    = optional(string)
      lambda_function_name = optional(string)
      http_integration_uri = optional(string)
      vpc_link_id          = optional(string)

      # aws_api_gateway_method fields
      authorization        = optional(string, "NONE") # NONE, CUSTOM, AWS_IAM, COGNITO_USER_POOLS
      api_key_required     = optional(bool, false)
      authorizer_id        = optional(string)
      authorization_scopes = optional(list(string), [])
      operation_name       = optional(string)
      request_models       = optional(map(string), {})
      request_validator_id = optional(string)
      request_parameters   = optional(map(bool), {})
    }))
  }))

  default = {}

  validation {
    condition = alltrue(flatten([
      for route_name, route in var.routes : [
        for method_name, method in route.methods :
        method.integration_type != "LAMBDA_PROXY" ||
        (
          try(length(method.lambda_invoke_arn) > 0, false) &&
          try(length(method.lambda_function_name) > 0, false)
        )
      ]
    ]))
    error_message = "For every route method with integration_type = \"LAMBDA_PROXY\", both lambda_invoke_arn and lambda_function_name must be set to non-empty strings."
  }

  # 2) For HTTP_PROXY, http_integration_uri must be set
  validation {
    condition = alltrue(flatten([
      for route_name, route in var.routes : [
        for method_name, method in route.methods :
        method.integration_type != "HTTP_PROXY" ||
        (
          try(length(method.http_integration_uri) > 0, false)
        )
      ]
    ]))
    error_message = "For every route method with integration_type = \"HTTP_PROXY\", http_integration_uri must be set to a non-empty string."
  }
}

variable "stage_name" {
  description = "Stage name for the API"
  type        = string
  default     = "api"
}

variable "tags" {
  description = "Tags to apply to created resources"
  type        = map(string)
  default     = {}
}

