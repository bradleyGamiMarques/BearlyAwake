resource "aws_iam_role" "web_deploy_preview" {
  name               = "bearlyawake-preview-web-deploy"
  assume_role_policy = data.aws_iam_policy_document.web_deploy_preview_assume_role.json

  tags = {
    ManagedBy   = "terraform"
    Environment = "preview"
    Purpose     = "preview-web-app-deploy"
  }
}

resource "aws_iam_policy" "web_deploy_preview_s3" {
  name   = "bearlyawake-preview-web-deploy-s3"
  policy = data.aws_iam_policy_document.web_deploy_preview_s3.json
}

resource "aws_iam_role_policy_attachment" "web_deploy_preview_attach" {
  role       = aws_iam_role.web_deploy_preview.name
  policy_arn = aws_iam_policy.web_deploy_preview_s3.arn
}

