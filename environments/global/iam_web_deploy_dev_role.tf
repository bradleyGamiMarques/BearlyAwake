data "aws_iam_policy_document" "web_deploy_dev_assume_role" {
  statement {
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [aws_iam_openid_connect_provider.github.arn]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:sub"
      values = [
        "repo:${local.github_org}/${local.github_repo}:pull_request",
        "repo:${local.github_org}/${local.github_repo}:ref:refs/heads/main",
      ]
    }
  }
}

resource "aws_iam_role" "web_deploy_dev" {
  name               = "bearlyawake-dev-web-deploy"
  assume_role_policy = data.aws_iam_policy_document.web_deploy_dev_assume_role.json

  tags = {
    ManagedBy   = "terraform"
    Environment = "dev"
    Purpose     = "web-app-deploy"
  }
}

data "aws_iam_policy_document" "web_deploy_dev_s3" {
  statement {
    actions = [
      "s3:ListBucket",
      "s3:PutObject",
      "s3:DeleteObject",
      "s3:AbortMultipartUpload",
    ]

    resources = [
      # Bucket itself (needed for ListBucket)
      "arn:aws:s3:::${local.dev_webapp_bucket_name}",

      # Objects in the bucket (needed for Put/Delete/Abort)
      "arn:aws:s3:::${local.dev_webapp_bucket_name}/*",
    ]
  }
  statement {
    actions = [
      "cloudfront:CreateInvalidation",
    ]
    resources = [
      local.dev_cloudfront_distribution_arn,
    ]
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

