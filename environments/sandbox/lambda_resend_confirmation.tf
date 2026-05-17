data "archive_file" "auth_api_resend_confirmation" {
  type        = "zip"
  source_file = "${path.module}/../../dist/resendconfirmation/bootstrap"
  output_path = "${path.module}/../../dist/resendconfirmation/bootstrap.zip"
}

resource "aws_lambda_function" "auth_api_resend_confirmation_lambda" {
  function_name    = "${local.name_prefix}-resend-confirmation"
  role             = aws_iam_role.lambda_cognito["resend_confirmation"].arn
  filename         = data.archive_file.auth_api_resend_confirmation.output_path
  source_code_hash = data.archive_file.auth_api_resend_confirmation.output_base64sha256
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["arm64"]
  timeout          = 5
  memory_size      = 512

  environment {
    variables = {
      USER_POOL_ID      = aws_cognito_user_pool.users.id
      CLIENT_ID         = aws_cognito_user_pool_client.web.id
      CLIENT_SECRET_ARN = aws_secretsmanager_secret.cognito_client.arn
    }
  }
  tags = local.common_tags
}

resource "aws_lambda_permission" "auth_api_resend_confirmation_apigw" {
  statement_id  = "AllowAPIGatewayInvokeAuthAPI"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.auth_api_resend_confirmation_lambda.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_api_gateway_rest_api.auth.execution_arn}/*/*"
}
