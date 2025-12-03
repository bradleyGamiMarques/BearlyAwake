data "aws_iam_policy_document" "web_deploy_dev_assume_role" {
  statement {
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [local.github_oidc_provider_arn]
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
      "arn:aws:s3:::${local.bucket_name}",

      # Objects in the bucket (needed for Put/Delete/Abort)
      "arn:aws:s3:::${local.bucket_name}/*",
    ]
  }
  statement {
    actions = [
      "cloudfront:CreateInvalidation",
    ]
    resources = [
      module.dev_static_site.cloudfront_distribution_arn,
    ]
  }
  statement {
    actions = [
      "cloudfront:ListDistributions",
    ]
    resources = ["*"]
  }
}
resource "aws_iam_role" "web_deploy_dev" {
  name               = "bearlyawake-dev-web-deploy"
  assume_role_policy = data.aws_iam_policy_document.web_deploy_dev_assume_role.json

  tags = {
    ManagedBy   = "terraform"
    Environment = "dev"
    Purpose     = "dev-web-app-deploy"
  }
}
