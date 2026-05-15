resource "aws_cloudwatch_log_group" "lambda_cognito" {
  for_each = local.cognito_actions

  name = "/aws/lambda/${local.name_prefix}-${replace(each.key, "_", "-")}"

  retention_in_days = 3

  tags = local.common_tags
}
