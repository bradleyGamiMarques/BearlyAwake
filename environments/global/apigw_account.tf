# Configure the account-level CloudWatch role for API Gateway
resource "aws_api_gateway_account" "this" {
  cloudwatch_role_arn = aws_iam_role.apigw_cloudwatch_logs.arn
}
