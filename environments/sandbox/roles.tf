# Dynamic Execution Roles
resource "aws_iam_role" "lambda_cognito" {
  for_each = local.cognito_actions

  name               = "${var.environment_name}-${var.app_name}-lambda-cognito-${replace(each.key, "_", "-")}-role"
  assume_role_policy = module.lambda_assume_role.json
  tags               = local.common_tags
}
