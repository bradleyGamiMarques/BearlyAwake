# Dynamic Execution Roles
resource "aws_iam_role" "lambda_cognito" {
  for_each = local.cognito_actions

  name               = "${local.name_prefix}-lambda-cognito-${replace(each.key, "_", "-")}-role"
  assume_role_policy = module.lambda_assume_role.json
  tags               = local.common_tags
}
