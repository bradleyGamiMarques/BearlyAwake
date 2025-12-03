module "web_deploy_dev_s3_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect = "Allow"
      actions = [
        "s3:ListBucket",
        "s3:PutObject",
        "s3:DeleteObject",
        "s3:AbortMultipartUpload",
      ]

      resources = [
        "arn:aws:s3:::${local.bucket_name}",
        "arn:aws:s3:::${local.bucket_name}/*",
      ]
    },
    {
      effect = "Allow"
      actions = [
        "cloudfront:CreateInvalidation",
      ]

      resources = [
        module.static_site_dev.cloudfront_distribution_arn,
      ]
    },
    {
      effect = "Allow"
      actions = [
        "cloudfront:ListDistributions",
      ]

      resources = ["*"]
    },
  ]
}

module "web_deploy_dev_assume_role_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect = "Allow"
      actions = [
        "sts:AssumeRoleWithWebIdentity",
      ]

      principals = [
        {
          type        = "Federated"
          identifiers = [local.github_oidc_provider_arn]
        }
      ]

      conditions = [
        {
          test     = "StringEquals"
          variable = "token.actions.githubusercontent.com:aud"
          values   = ["sts.amazonaws.com"]
        },
        {
          test     = "StringEquals"
          variable = "token.actions.githubusercontent.com:sub"
          values = [
            "repo:${local.github_org}/${local.github_repo}:pull_request",
            "repo:${local.github_org}/${local.github_repo}:ref:refs/heads/main",
          ]
        },
      ]
    }
  ]
}


resource "aws_iam_policy" "web_deploy_dev" {
  name   = "bearlyawake-web-deploy-dev"
  policy = module.web_deploy_dev_s3_policy_document.json
}

resource "aws_iam_role_policy_attachment" "web_deploy_dev_attach" {
  role       = aws_iam_role.web_deploy_dev.name
  policy_arn = aws_iam_policy.web_deploy_dev.arn
}
