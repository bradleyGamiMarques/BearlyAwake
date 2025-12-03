# iam role used by Github Actions to deploy the static site resources
# into an S3 bucket
resource "aws_iam_role" "web_deploy_dev" {
  name               = "bearlyawake-web-deploy-dev"
  assume_role_policy = module.web_deploy_dev_assume_role_policy_document.json

  tags = {
    ManagedBy   = "terraform"
    Environment = "dev"
    Purpose     = "web-deploy-dev"
  }
}
