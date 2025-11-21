resource "aws_iam_role" "web_deploy_dev" {
  name               = "bearlyawake-dev-web-deploy"
  assume_role_policy = data.aws_iam_policy_document.web_deploy_dev_assume_role.json

  tags = {
    ManagedBy   = "terraform"
    Environment = "dev"
    Purpose     = "dev-web-app-deploy"
  }
}

resource "aws_iam_policy" "web_deploy_dev_s3" {
  name   = "bearlyawake-dev-web-deploy-s3"
  policy = data.aws_iam_policy_document.web_deploy_dev_s3.json
}

resource "aws_iam_role_policy_attachment" "web_deploy_dev_attach" {
  role       = aws_iam_role.web_deploy_dev.name
  policy_arn = aws_iam_policy.web_deploy_dev_s3.arn
}

