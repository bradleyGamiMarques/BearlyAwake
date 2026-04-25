# IAM role used by API Gateway to write logs to CloudWatch 
resource "aws_iam_role" "apigw_cloudwatch_logs" {
  name               = "bearlyawake-apigw-cloudwatch-logs"
  assume_role_policy = module.apigw_cloudwatch_assume_role_policy_document.json
  tags = {
    ManagedBy   = "terraform"
    Environment = "global"
    Purpose     = "apigw-cloudwatch-logs"
  }
}

