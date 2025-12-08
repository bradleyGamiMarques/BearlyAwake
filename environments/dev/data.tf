data "aws_caller_identity" "current" {}
data "aws_region" "current" {}

data "aws_iam_role" "web_deploy_dev" {
  name = "bearlyawake-web-deploy-dev"
}
