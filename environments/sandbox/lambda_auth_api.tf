module "auth_api_lambda_assume_role_policy" {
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

resource "aws_iam_role" "auth_api_lambda" {
  name               = "${local.name_prefix}-auth-api-role"
  assume_role_policy = module.auth_api_lambda_assume_role_policy.json
  tags               = local.common_tags
}

# Basic CloudWatch Logs permissions.
resource "aws_iam_role_policy_attachment" "auth_api_lambda_basic" {
  role       = aws_iam_role.auth_api_lambda.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Cognito permissions, scoped to this environment's user pool. Only the
# actions the handlers actually call are granted — keeping this minimal
# means a compromised Lambda can't escalate to admin operations like
# AdminCreateUser or ListUsers.
module "auth_api_cognito_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect = "Allow"
      actions = [
        "cognito-idp:SignUp",
        "cognito-idp:ConfirmSignUp",
        "cognito-idp:ResendConfirmationCode",
        "cognito-idp:AdminInitiateAuth",
        "cognito-idp:ForgotPassword",
        "cognito-idp:ConfirmForgotPassword",
        "cognito-idp:RevokeToken",
      ]
      resources = [aws_cognito_user_pool.users.arn]
    }
  ]
}

resource "aws_iam_role_policy" "auth_api_cognito" {
  name   = "${local.name_prefix}-auth-api-cognito"
  role   = aws_iam_role.auth_api_lambda.id
  policy = module.auth_api_cognito_policy_document.json
}

# Read the Cognito client secret at cold-start so the handler can
# derive SECRET_HASH on every credentialed Cognito call.
module "auth_api_secretsmanager_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect    = "Allow"
      actions   = ["secretsmanager:GetSecretValue"]
      resources = [aws_secretsmanager_secret.cognito_client.arn]
    }
  ]
}

resource "aws_iam_role_policy" "auth_api_secretsmanager" {
  name   = "${local.name_prefix}-read-secretsmanager-cognito-client-secret-auth-api-permission"
  role   = aws_iam_role.auth_api_lambda.id
  policy = module.auth_api_secretsmanager_policy_document.json
}

data "archive_file" "auth_api" {
  type        = "zip"
  source_file = "${path.module}/../../dist/auth-api/bootstrap"
  output_path = "${path.module}/../../dist/auth-api/bootstrap.zip"
}

resource "aws_lambda_function" "auth_api" {
  function_name    = "${local.name_prefix}-auth-api"
  role             = aws_iam_role.auth_api_lambda.arn
  filename         = data.archive_file.auth_api.output_path
  source_code_hash = data.archive_file.auth_api.output_base64sha256
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["arm64"]
  timeout          = 10
  memory_size      = 256

  environment {
    variables = {
      USER_POOL_ID      = aws_cognito_user_pool.users.id
      CLIENT_ID         = aws_cognito_user_pool_client.web.id
      CLIENT_SECRET_ARN = aws_secretsmanager_secret.cognito_client.arn
    }
  }

  tags = local.common_tags
}
