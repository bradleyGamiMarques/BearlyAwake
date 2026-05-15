module "custom_message_lambda_assume_role_policy" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect  = "Allow"
      actions = ["sts:AssumeRole"]
      principals = [
        {
          type        = "Service"
          identifiers = ["lambda.amazonaws.com"]
        }
      ]
    }
  ]
}

resource "aws_iam_role" "custom_message_lambda" {
  name               = "${local.name_prefix}-custom-message-role"
  assume_role_policy = module.custom_message_lambda_assume_role_policy.json
  tags               = local.common_tags
}

# Cognito invokes this Lambda; the Lambda doesn't call AWS APIs back,
# so basic execution (CloudWatch Logs only) is sufficient.
resource "aws_iam_role_policy_attachment" "custom_message_lambda_basic" {
  role       = aws_iam_role.custom_message_lambda.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

data "archive_file" "custom_message" {
  type        = "zip"
  source_file = "${path.module}/../../dist/custom-message/bootstrap"
  output_path = "${path.module}/../../dist/custom-message/bootstrap.zip"
}

resource "aws_lambda_function" "custom_message" {
  function_name    = "${local.name_prefix}-custom-message"
  role             = aws_iam_role.custom_message_lambda.arn
  filename         = data.archive_file.custom_message.output_path
  source_code_hash = data.archive_file.custom_message.output_base64sha256
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["arm64"]
  timeout          = 5
  memory_size      = 128

  tags = local.common_tags
}

# Allow Cognito to invoke this Lambda for our user pool only.
resource "aws_lambda_permission" "custom_message_cognito" {
  statement_id  = "AllowCognitoInvokeCustomMessage"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.custom_message.function_name
  principal     = "cognito-idp.amazonaws.com"
  source_arn    = aws_cognito_user_pool.users.arn
}
