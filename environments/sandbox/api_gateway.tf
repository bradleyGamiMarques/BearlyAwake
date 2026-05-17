# JSON Schemas for each route's request body. API Gateway validates
# incoming bodies against these before invoking Lambda — defense-in-depth
# on top of WAF and free 400s for fuzz/malformed traffic.
# additionalProperties=false rejects unknown fields. Schemas are draft-04
# (the version API Gateway supports).
#
# Length and pattern constraints are sourced from Cognito itself, not from
# the Go structs in internal/auth/models.go (those are bare strings):
#
#   email   minLength=5, maxLength=256 — matches the string_attribute_constraints
#                                         block on the email schema in cognito.tf
#   password minLength=8                — matches password_policy.minimum_length in cognito.tf
#   password maxLength=256              — AWS Cognito documented service limit
#   code    pattern=^[0-9]{6}$          — Cognito's CONFIRM_WITH_CODE always issues
#                                         a 6-digit numeric code; not configurable
#   refresh_token maxLength=4096        — defensive body-size guard, not a Cognito
#                                         limit. Real refresh tokens are ~600-800
#                                         chars; 4096 is generous headroom while
#                                         catching obviously absurd payloads.
#                                         No minLength because there's no documented
#                                         floor and a wrong token will fail at Cognito.
#
# WARNING: when changing the password policy or email attribute constraints
# in cognito.tf, update the matching bounds below in the same commit, or
# API Gateway will reject requests Cognito would have accepted (or vice versa).
locals {
  auth_request_schemas = {
    "sign-up" = {
      title    = "SignUpRequest"
      required = ["email", "password"]
      properties = {
        email    = { type = "string", format = "email", minLength = 5, maxLength = 256 }
        password = { type = "string", minLength = 8, maxLength = 256 }
      }
    }
    "confirm-sign-up" = {
      title    = "ConfirmSignUpRequest"
      required = ["email", "code"]
      properties = {
        email   = { type = "string", format = "email", minLength = 5, maxLength = 256 }
        code    = { type = "string", pattern = "^[0-9]{6}$" }
        session = { type = "string", minLength = 20, maxLength = 2048 }
      }
    }
    # Session bounds match Cognito's SignUp/ConfirmSignUp Session field
    # constraints (Min 20, Max 2048 per the API reference).
    "auto-sign-in" = {
      title    = "AutoSignInRequest"
      required = ["email", "session"]
      properties = {
        email   = { type = "string", format = "email", minLength = 5, maxLength = 256 }
        session = { type = "string", minLength = 20, maxLength = 2048 }
      }
    }
    "resend-confirmation" = {
      title    = "ResendConfirmationRequest"
      required = ["email"]
      properties = {
        email = { type = "string", format = "email", minLength = 5, maxLength = 256 }
      }
    }
    "sign-in" = {
      title    = "SignInRequest"
      required = ["email", "password"]
      properties = {
        email    = { type = "string", format = "email", minLength = 5, maxLength = 256 }
        password = { type = "string", minLength = 8, maxLength = 256 }
      }
    }
    "forgot-password" = {
      title    = "ForgotPasswordRequest"
      required = ["email"]
      properties = {
        email = { type = "string", format = "email", minLength = 5, maxLength = 256 }
      }
    }
    "reset-password" = {
      title    = "ResetPasswordRequest"
      required = ["email", "code", "new_password"]
      properties = {
        email        = { type = "string", format = "email", minLength = 5, maxLength = 256 }
        code         = { type = "string", pattern = "^[0-9]{6}$" }
        new_password = { type = "string", minLength = 8, maxLength = 256 }
      }
    }
    "refresh" = {
      title    = "RefreshRequest"
      required = ["refresh_token", "username"]
      properties = {
        refresh_token = { type = "string", maxLength = 4096 }
        # username is the cognito:username claim the proxy reads from
        # the id-token cookie. For pools with username_attributes set
        # (this one) it's a Cognito-generated UUID-shaped identifier,
        # NOT the email. Cognito needs it to derive SECRET_HASH against
        # the original account on REFRESH_TOKEN_AUTH. Bounds cover the
        # UUID case (36 chars) up to the email-attribute maxLength (256)
        # so the schema stays correct if the pool config ever flips to
        # an aliases-style setup. No format constraint because Cognito's
        # UUIDs don't conform to RFC 4122 (the third group can start with
        # a non-version digit).
        username = { type = "string", minLength = 1, maxLength = 256 }
      }
    }
    "sign-out" = {
      title    = "SignOutRequest"
      required = ["refresh_token"]
      properties = {
        refresh_token = { type = "string", maxLength = 4096 }
      }
    }
  }
}

resource "aws_api_gateway_rest_api" "auth" {
  name        = "${local.name_prefix}-auth-apigw"
  description = "BearlyAwake auth HTTP API (sign-up, sign-in, password recovery, refresh, sign-out)."

  # Require that clients invoke the api using the custom domain name
  disable_execute_api_endpoint = true

  endpoint_configuration {
    types = ["REGIONAL"]
  }

  tags = local.common_tags
}

# Intermediate /auth resource. Leaf resources hang off this one.
resource "aws_api_gateway_resource" "auth" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_rest_api.auth.root_resource_id
  path_part   = "auth"
}

# Each leaf becomes /auth/<route>. The auth-api Lambda dispatches on
# event.Resource (e.g. "/auth/sign-up") via the routes map in handler.go.
resource "aws_api_gateway_resource" "auth_route" {
  for_each    = local.auth_routes
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = each.key
}

# Dedicated resource for /auth/sign-up.
resource "aws_api_gateway_resource" "auth_route_signup" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "sign-up"
}

# Dedicated resource for /auth/confirm-sign-up.
resource "aws_api_gateway_resource" "auth_route_confirm_sign_up" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "confirm-sign-up"
}

# Dedicated resource for /auth/auto-sign-in.
resource "aws_api_gateway_resource" "auth_route_auto_sign_in" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "auto-sign-in"
}

# Dedicated resource for /auth/resend-confirmation.
resource "aws_api_gateway_resource" "auth_route_resend_confirmation" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "resend-confirmation"
}

# Dedicated resource for /auth/sign-in.
resource "aws_api_gateway_resource" "auth_route_sign_in" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "sign-in"
}

# Dedicated resource for /auth/forgot-password.
resource "aws_api_gateway_resource" "auth_route_forgot_password" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "forgot-password"
}

# Dedicated resource for /auth/reset-password.
resource "aws_api_gateway_resource" "auth_route_reset_password" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "reset-password"
}

# Dedicated resource for /auth/refresh.
resource "aws_api_gateway_resource" "auth_route_refresh" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "refresh"
}

# Dedicated resource for /auth/sign-out.
resource "aws_api_gateway_resource" "auth_route_sign_out" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  parent_id   = aws_api_gateway_resource.auth.id
  path_part   = "sign-out"
}

# Single body validator covers every method. Body-only — we don't put
# anything in headers or query parameters that needs schema validation.
resource "aws_api_gateway_request_validator" "body" {
  name                        = "${local.name_prefix}-auth-body"
  rest_api_id                 = aws_api_gateway_rest_api.auth.id
  validate_request_body       = true
  validate_request_parameters = false
}

# One model per route, keyed by the same path part as auth_routes so each
# method can reference its sibling model via aws_api_gateway_model.auth_request[each.key].
resource "aws_api_gateway_model" "auth_request" {
  for_each     = local.auth_request_schemas
  rest_api_id  = aws_api_gateway_rest_api.auth.id
  name         = each.value.title
  content_type = "application/json"
  schema = jsonencode({
    "$schema"            = "http://json-schema.org/draft-04/schema#"
    title                = each.value.title
    type                 = "object"
    additionalProperties = false
    required             = each.value.required
    properties           = each.value.properties
  })
}

# All routes are POST and unauthenticated (the auth flow is what produces
# tokens; the routes themselves can't require them). The request validator
# rejects malformed bodies before the Lambda is ever invoked — see the
# auth_request_schemas locals at the top of this file.
resource "aws_api_gateway_method" "auth_route_post" {
  for_each       = local.auth_routes
  rest_api_id    = aws_api_gateway_rest_api.auth.id
  resource_id    = aws_api_gateway_resource.auth_route[each.key].id
  http_method    = "POST"
  authorization  = "NONE"
  operation_name = each.value

  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request[each.key].name
  }
}

resource "aws_api_gateway_method" "auth_route_signup_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_signup.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "signUp"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["sign-up"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_signup_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_signup.id
  http_method             = aws_api_gateway_method.auth_route_signup_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_signup_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_confirm_sign_up_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_confirm_sign_up.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "confirmSignUp"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["confirm-sign-up"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_confirm_sign_up_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_confirm_sign_up.id
  http_method             = aws_api_gateway_method.auth_route_confirm_sign_up_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_confirm_sign_up_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_auto_sign_in_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_auto_sign_in.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "autoSignIn"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["auto-sign-in"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_auto_sign_in_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_auto_sign_in.id
  http_method             = aws_api_gateway_method.auth_route_auto_sign_in_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_auto_sign_in_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_resend_confirmation_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_resend_confirmation.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "resendConfirmation"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["resend-confirmation"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_resend_confirmation_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_resend_confirmation.id
  http_method             = aws_api_gateway_method.auth_route_resend_confirmation_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_resend_confirmation_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_sign_in_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_sign_in.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "signIn"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["sign-in"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_sign_in_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_sign_in.id
  http_method             = aws_api_gateway_method.auth_route_sign_in_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_sign_in_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_forgot_password_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_forgot_password.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "forgotPassword"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["forgot-password"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_forgot_password_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_forgot_password.id
  http_method             = aws_api_gateway_method.auth_route_forgot_password_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_forgot_password_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_reset_password_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_reset_password.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "resetPassword"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["reset-password"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_reset_password_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_reset_password.id
  http_method             = aws_api_gateway_method.auth_route_reset_password_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_reset_password_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_refresh_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_refresh.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "refresh"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["refresh"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_refresh_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_refresh.id
  http_method             = aws_api_gateway_method.auth_route_refresh_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_refresh_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

resource "aws_api_gateway_method" "auth_route_sign_out_post" {
  rest_api_id          = aws_api_gateway_rest_api.auth.id
  resource_id          = aws_api_gateway_resource.auth_route_sign_out.id
  http_method          = "POST"
  authorization        = "NONE"
  operation_name       = "signOut"
  request_validator_id = aws_api_gateway_request_validator.body.id
  request_models = {
    "application/json" = aws_api_gateway_model.auth_request["sign-out"].name
  }
}

resource "aws_api_gateway_integration" "auth_route_sign_out_lambda" {
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route_sign_out.id
  http_method             = aws_api_gateway_method.auth_route_sign_out_post.http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api_sign_out_lambda.invoke_arn
  timeout_milliseconds    = 5500
}

# AWS_PROXY integration sends the full event to the Lambda and uses the
# Lambda's response shape directly. integration_http_method is always POST
# for AWS_PROXY regardless of the method clients use.
resource "aws_api_gateway_integration" "auth_route_lambda" {
  for_each                = local.auth_routes
  rest_api_id             = aws_api_gateway_rest_api.auth.id
  resource_id             = aws_api_gateway_resource.auth_route[each.key].id
  http_method             = aws_api_gateway_method.auth_route_post[each.key].http_method
  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = aws_lambda_function.auth_api.invoke_arn
}

# Single permission scoped to this API. /*/* covers all stages + all methods
# under this REST API; tighter would be /sandbox/POST/auth/* but the wildcard
# survives stage renames without churn.
resource "aws_lambda_permission" "auth_api_apigw" {
  statement_id  = "AllowAPIGatewayInvokeAuthAPI"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.auth_api.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_api_gateway_rest_api.auth.execution_arn}/*/*"
}

# Hash of every routing-relevant resource. Any structural change forces
# create_before_destroy on the deployment so the new wiring activates without
# downtime.
// Override the default gateway response for schema-validation failures so it
// matches the Lambda's {error: {code, message}} envelope. Without this, the
// validator returns the raw {"message": "Invalid request body"} which the
// frontend api-client falls back to a generic "Request failed." for — the
// same generic error the user would see for any other unmapped failure.
resource "aws_api_gateway_gateway_response" "bad_request_body" {
  rest_api_id   = aws_api_gateway_rest_api.auth.id
  response_type = "BAD_REQUEST_BODY"
  status_code   = "400"

  response_templates = {
    "application/json" = "{\"error\":{\"code\":\"INVALID_REQUEST\",\"message\":\"Request data is missing or malformed.\"}}"
  }
}

resource "aws_api_gateway_deployment" "auth" {
  rest_api_id = aws_api_gateway_rest_api.auth.id

  triggers = {
    redeploy = sha1(jsonencode([
      aws_api_gateway_resource.auth.id,
      [for r in aws_api_gateway_resource.auth_route : r.id],
      [for m in aws_api_gateway_method.auth_route_post : m.id],
      [for i in aws_api_gateway_integration.auth_route_lambda : i.id],
      aws_api_gateway_resource.auth_route_signup.id,
      aws_api_gateway_method.auth_route_signup_post.id,
      aws_api_gateway_integration.auth_route_signup_lambda.id,
      aws_api_gateway_resource.auth_route_confirm_sign_up.id,
      aws_api_gateway_method.auth_route_confirm_sign_up_post.id,
      aws_api_gateway_integration.auth_route_confirm_sign_up_lambda.id,
      aws_api_gateway_resource.auth_route_auto_sign_in.id,
      aws_api_gateway_method.auth_route_auto_sign_in_post.id,
      aws_api_gateway_integration.auth_route_auto_sign_in_lambda.id,
      aws_api_gateway_resource.auth_route_resend_confirmation.id,
      aws_api_gateway_method.auth_route_resend_confirmation_post.id,
      aws_api_gateway_integration.auth_route_resend_confirmation_lambda.id,
      aws_api_gateway_resource.auth_route_sign_in.id,
      aws_api_gateway_method.auth_route_sign_in_post.id,
      aws_api_gateway_integration.auth_route_sign_in_lambda.id,
      aws_api_gateway_resource.auth_route_forgot_password.id,
      aws_api_gateway_method.auth_route_forgot_password_post.id,
      aws_api_gateway_integration.auth_route_forgot_password_lambda.id,
      aws_api_gateway_resource.auth_route_reset_password.id,
      aws_api_gateway_method.auth_route_reset_password_post.id,
      aws_api_gateway_integration.auth_route_reset_password_lambda.id,
      aws_api_gateway_resource.auth_route_refresh.id,
      aws_api_gateway_method.auth_route_refresh_post.id,
      aws_api_gateway_integration.auth_route_refresh_lambda.id,
      aws_api_gateway_resource.auth_route_sign_out.id,
      aws_api_gateway_method.auth_route_sign_out_post.id,
      aws_api_gateway_integration.auth_route_sign_out_lambda.id,
      aws_api_gateway_request_validator.body.id,
      aws_api_gateway_gateway_response.bad_request_body.response_templates,
      local.auth_request_schemas,
      aws_lambda_function.auth_api.source_code_hash,
      aws_lambda_function.auth_api_signup_lambda.source_code_hash,
      aws_lambda_function.auth_api_confirm_sign_up_lambda.source_code_hash,
      aws_lambda_function.auth_api_auto_sign_in_lambda.source_code_hash,
      aws_lambda_function.auth_api_resend_confirmation_lambda.source_code_hash,
      aws_lambda_function.auth_api_sign_in_lambda.source_code_hash,
      aws_lambda_function.auth_api_forgot_password_lambda.source_code_hash,
      aws_lambda_function.auth_api_reset_password_lambda.source_code_hash,
      aws_lambda_function.auth_api_refresh_lambda.source_code_hash,
      aws_lambda_function.auth_api_sign_out_lambda.source_code_hash,
    ]))
  }

  lifecycle {
    create_before_destroy = true
  }

  depends_on = [
    aws_api_gateway_integration.auth_route_signup_lambda,
    aws_api_gateway_integration.auth_route_confirm_sign_up_lambda,
    aws_api_gateway_integration.auth_route_auto_sign_in_lambda,
    aws_api_gateway_integration.auth_route_resend_confirmation_lambda,
    aws_api_gateway_integration.auth_route_sign_in_lambda,
    aws_api_gateway_integration.auth_route_forgot_password_lambda,
    aws_api_gateway_integration.auth_route_reset_password_lambda,
    aws_api_gateway_integration.auth_route_refresh_lambda,
    aws_api_gateway_integration.auth_route_sign_out_lambda,
  ]
}

resource "aws_api_gateway_stage" "auth" {
  rest_api_id   = aws_api_gateway_rest_api.auth.id
  deployment_id = aws_api_gateway_deployment.auth.id
  stage_name    = var.environment_name

  tags = local.common_tags
}

# Execution logging at INFO captures method, path, and status to CloudWatch
# without dumping request/response bodies — important because bodies contain
# passwords, codes, and tokens. data_trace_enabled stays false for the same reason.
resource "aws_api_gateway_method_settings" "auth" {
  rest_api_id = aws_api_gateway_rest_api.auth.id
  stage_name  = aws_api_gateway_stage.auth.stage_name
  method_path = "*/*"

  settings {
    metrics_enabled    = true
    logging_level      = "INFO"
    data_trace_enabled = false
  }
}

# Custom domain api.bearlyawake.io (regional). Cert comes from the wildcard
# *.bearlyawake.io provisioned in environments/global.
resource "aws_api_gateway_domain_name" "api" {
  domain_name              = local.api_domain_name
  regional_certificate_arn = data.aws_acm_certificate.site_cert.arn

  endpoint_configuration {
    types = ["REGIONAL"]
  }

  tags = local.common_tags
}

# Maps https://api.bearlyawake.io/v1/* to the sandbox stage of the auth API.
# The /v1 prefix is consumed here; the API sees /auth/sign-up etc. directly.
resource "aws_api_gateway_base_path_mapping" "v1" {
  api_id      = aws_api_gateway_rest_api.auth.id
  stage_name  = aws_api_gateway_stage.auth.stage_name
  domain_name = aws_api_gateway_domain_name.api.domain_name
  base_path   = var.api_base_path
}

resource "aws_route53_record" "api" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = local.api_domain_name
  type    = "A"

  alias {
    name                   = aws_api_gateway_domain_name.api.regional_domain_name
    zone_id                = aws_api_gateway_domain_name.api.regional_zone_id
    evaluate_target_health = false
  }
}
