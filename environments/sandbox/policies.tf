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

# Least Privilege Policy Document Generation
module "lambda_cognito_least_privilege_policy_documents" {
  source   = "../../modules/iam_policy_document"
  for_each = local.cognito_actions

  statements = [
    {
      effect    = "Allow"
      actions   = [each.value]
      resources = [aws_cognito_user_pool.users.arn]
    },
    {
      effect = "Allow"
      actions = [
        "logs:CreateLogStream",
        "logs:PutLogEvents"
      ]
      resources = ["${aws_cloudwatch_log_group.lambda_cognito[each.key].arn}:*"]
    }
  ]
}

resource "aws_iam_role_policy" "lambda_cognito" {
  for_each = local.cognito_actions

  # Dynamically naming each policy (e.g., "cognito-sign-up-permission")
  name = "cognito-${replace(each.key, "_", "-")}-permission"
  role = aws_iam_role.lambda_cognito[each.key].id

  policy = module.lambda_cognito_least_privilege_policy_documents[each.key].json
}


