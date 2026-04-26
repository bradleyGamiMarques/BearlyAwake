# Permissions policy: allow apigw to write logs to CloudWatch logs
module "apigw_cloudwatch_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect = "Allow"
      actions = [
        "logs:CreateLogGroup",
        "logs:CreateLogStream",
        "logs:DescribeLogGroups",
        "logs:DescribeLogStreams",
        "logs:PutLogEvents",
        "logs:GetLogEvents",
        "logs:FilterLogEvents",
      ]

      resources = [
        "arn:aws:logs:*:${data.aws_caller_identity.current.account_id}:*",
      ]
    }
  ]
}

resource "aws_iam_role_policy" "apigw_cloudwatch_logs" {
  name   = "bearlyawake-apigw-cloudwatch-logs"
  role   = aws_iam_role.apigw_cloudwatch_logs.id
  policy = module.apigw_cloudwatch_policy_document.json
}

# # Trust policy: allow API Gateway to assume the role
module "apigw_cloudwatch_assume_role_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect  = "Allow"
      actions = ["sts:AssumeRole"]
      principals = [
        {
          type        = "Service"
          identifiers = ["apigateway.amazonaws.com"]
        }
      ]
    }
  ]
}
