data "archive_file" "auth_api_sign_in" {
  type        = "zip"
  source_file = "${path.module}/../../dist/signin/bootstrap"
  output_path = "${path.module}/../../dist/signin/bootstrap.zip"
}

resource "aws_lambda_function" "auth_api_sign_in_lambda" {
  function_name    = "${local.name_prefix}-sign-in"
  role             = aws_iam_role.lambda_cognito["sign_in"].arn
  filename         = data.archive_file.auth_api_sign_in.output_path
  source_code_hash = data.archive_file.auth_api_sign_in.output_base64sha256
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["arm64"]
  timeout          = 5
  memory_size      = 512

  environment {
    variables = {
      CLIENT_ID         = aws_cognito_user_pool_client.web.id
      CLIENT_SECRET_ARN = aws_secretsmanager_secret.cognito_client.arn
    }
  }
  tags = local.common_tags
}

resource "aws_lambda_permission" "auth_api_sign_in_apigw" {
  statement_id  = "AllowAPIGatewayInvokeAuthAPI"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.auth_api_sign_in_lambda.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_api_gateway_rest_api.auth.execution_arn}/*/*"
}
