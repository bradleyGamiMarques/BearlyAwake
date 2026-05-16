# Base Assume Role Policy for Lambda
module "lambda_assume_role" {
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

# Cognito action policy — one statement per Lambda, scoped to this user pool.
module "lambda_cognito_policy_documents" {
  source   = "../../modules/iam_policy_document"
  for_each = local.cognito_actions

  statements = [
    {
      effect    = "Allow"
      actions   = [each.value]
      resources = [aws_cognito_user_pool.users.arn]
    }
  ]
}

# CloudWatch Logs policy — scoped to each Lambda's own log group.
module "lambda_cloudwatch_policy_documents" {
  source   = "../../modules/iam_policy_document"
  for_each = local.cognito_actions

  statements = [
    {
      effect    = "Allow"
      actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
      resources = ["${aws_cloudwatch_log_group.lambda_cognito[each.key].arn}:*"]
    }
  ]
}

# Secrets Manager read policy — one shared document, attached to every
# per-route Lambda role. Scoped to the single Cognito client-secret
# entry so a compromised Lambda can't read other secrets.
module "lambda_secretsmanager_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect    = "Allow"
      actions   = ["secretsmanager:GetSecretValue"]
      resources = [aws_secretsmanager_secret.cognito_client.arn]
    }
  ]
}

resource "aws_iam_role_policy" "lambda_cognito" {
  for_each = local.cognito_actions

  name   = "cognito-${replace(each.key, "_", "-")}-permission"
  role   = aws_iam_role.lambda_cognito[each.key].id
  policy = module.lambda_cognito_policy_documents[each.key].json
}

resource "aws_iam_role_policy" "lambda_cloudwatch" {
  for_each = local.cognito_actions

  name   = "cloudwatch-${replace(each.key, "_", "-")}-permission"
  role   = aws_iam_role.lambda_cognito[each.key].id
  policy = module.lambda_cloudwatch_policy_documents[each.key].json
}

resource "aws_iam_role_policy" "lambda_secretsmanager" {
  for_each = local.cognito_actions

  name   = "read-secretsmanager-cognito-client-secret-${replace(each.key, "_", "-")}-permission"
  role   = aws_iam_role.lambda_cognito[each.key].id
  policy = module.lambda_secretsmanager_policy_document.json
}


