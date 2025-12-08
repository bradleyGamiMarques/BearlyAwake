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

# IAM role used by CI to deploy the dev web app
resource "aws_iam_role" "web_deploy_dev" {
  name               = "bearlyawake-web-deploy-dev"
  assume_role_policy = module.assume_role_with_web_identity_policy_document.json
  tags = {
    ManagedBy   = "terraform"
    Environment = "global"
    Purpose     = "Deploy web assets to dev"
  }
}

# IAM role used by CI to deploy per PR preview web apps 
resource "aws_iam_role" "web_deploy_ephemeral" {
  name               = "bearlyawake-web-deploy-ephemeral"
  assume_role_policy = module.assume_role_with_web_identity_policy_document.json
  tags = {
    ManagedBy   = "terraform"
    Environment = "global"
    Purpose     = "Deploy web assets to ephemeral"
  }
}

# IAM role used by CI to deploy terraform infra changes
resource "aws_iam_role" "terraform_deploy" {
  name               = "terraform-deploy-role"
  assume_role_policy = module.assume_role_with_web_identity_policy_document.json

  tags = {
    ManagedBy = "terraform"
    Purpose   = "terraform-deploy"
  }
}
# **********************************************
# Policy attachments for terraform-deploy-role *
# **********************************************
resource "aws_iam_role_policy_attachment" "terraform_power_user" {
  role       = aws_iam_role.terraform_deploy.name
  policy_arn = "arn:aws:iam::aws:policy/PowerUserAccess"
}

resource "aws_iam_role_policy_attachment" "terraform_cloudfront" {
  role       = aws_iam_role.terraform_deploy.name
  policy_arn = "arn:aws:iam::aws:policy/CloudFrontFullAccess"
}

resource "aws_iam_role_policy_attachment" "terraform_acm" {
  role       = aws_iam_role.terraform_deploy.name
  policy_arn = "arn:aws:iam::aws:policy/AWSCertificateManagerFullAccess"
}

resource "aws_iam_role_policy_attachment" "terraform_route53" {
  role       = aws_iam_role.terraform_deploy.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonRoute53FullAccess"
}

resource "aws_iam_role_policy_attachment" "terraform_iam_full_access" {
  role       = aws_iam_role.terraform_deploy.name
  policy_arn = "arn:aws:iam::aws:policy/IAMFullAccess"
}
