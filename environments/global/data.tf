data "aws_caller_identity" "current" {}

data "aws_iam_policy_document" "web_deploy_preview_assume_role" {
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

data "aws_iam_policy_document" "web_deploy_preview_s3" {
  statement {
    actions = [
      "s3:ListBucket",
      "s3:PutObject",
      "s3:DeleteObject",
      "s3:AbortMultipartUpload",
    ]

    resources = [
      # Bucket itself (needed for ListBucket)
      "arn:aws:s3:::${local.preview_webapp_bucket_name}",

      # Objects in the bucket (needed for Put/Delete/Abort)
      "arn:aws:s3:::${local.preview_webapp_bucket_name}/*",
    ]
  }
  statement {
    actions = [
      "cloudfront:CreateInvalidation",
    ]
    resources = [
      local.preview_cloudfront_distribution_arn,
    ]
  }
  statement {
    actions = [
      "cloudfront:ListDistributions",
    ]
    resources = ["*"]
  }
}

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
      "arn:aws:s3:::${data.terraform_remote_state.dev.outputs.bucket_name}",

      # Objects in the bucket (needed for Put/Delete/Abort)
      "arn:aws:s3:::${data.terraform_remote_state.dev.outputs.bucket_name}/*",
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
  statement {
    actions = [
      "cloudfront:ListDistributions",
    ]
    resources = ["*"]
  }
}
