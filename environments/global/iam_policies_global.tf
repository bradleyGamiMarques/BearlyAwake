# Permissions policy: allow writing logs to CloudWatch logs
module "apigw_cloudwatch_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect = "Allow"
      actions = [
        "logs:CreateLogGroup",
        "logs:CreateLogStream",
        "logs:DescribeLogGroups",
        "logs:DescribeLogStreams",
        "logs:PutLogEvents",
        "logs:GetLogEvents",
        "logs:FilterLogEvents",
      ]

      resources = [
        "arn:aws:logs:*:${data.aws_caller_identity.current.account_id}:*",
      ]
    }
  ]
}

resource "aws_iam_role_policy" "apigw_cloudwatch_logs" {
  name   = "bearlyawake-apigw-cloudwatch-logs"
  role   = aws_iam_role.apigw_cloudwatch_logs.id
  policy = module.apigw_cloudwatch_policy_document.json
}

# Trust policy: allow API Gateway to assume the role
module "apigw_cloudwatch_assume_role_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect  = "Allow"
      actions = ["sts:AssumeRole"]
      principals = [
        {
          type        = "Service"
          identifiers = ["apigateway.amazonaws.com"]
        }
      ]
    }
  ]
}

# Trust Policy: allow GitHub OIDC to assume a role
# Used by bearlyawake-web-deploy-preview to deploy
# static content to an S3 bucket from CI
# Used by terraform-deploy-role to deploy infra changes from CI
module "assume_role_with_web_identity_policy_document" {
  source = "../../modules/iam_policy_document"
  statements = [
    {
      effect  = "Allow"
      actions = ["sts:AssumeRoleWithWebIdentity"]

      principals = [
        {
          type        = "Federated"
          identifiers = [aws_iam_openid_connect_provider.github.arn]
        }
      ]
      conditions = [
        {
          # Github OIDC provider is allowed to call sts.amazonaws.com
          test     = "StringEquals"
          variable = "token.actions.githubusercontent.com:aud"
          values   = ["sts.amazonaws.com"]
        },
        {
          # Allow this role to be assumed by:
          # - any workflow run for PRs in this repo
          # - any workflow run on the main branch in this repo
          test     = "StringEquals"
          variable = "token.actions.githubusercontent.com:sub"
          values = [
            "repo:${local.github_org}/${local.github_repo}:pull_request",
            "repo:${local.github_org}/${local.github_repo}:ref:refs/heads/main",
          ]
        }
      ]
    }
  ]
}

# Permissions policy: allow deploying static content to S3 and
# creating CloudFront invalidations
module "web_deploy_preview_s3_policy_document" {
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
        # Bucket itself (needed for ListBucket)
        "arn:aws:s3:::${local.preview_webapp_bucket_name}",

        # Objects in the bucket (needed for Put/Delete/Abort)
        "arn:aws:s3:::${local.preview_webapp_bucket_name}/*",
      ]
    },
    {
      effect = "Allow"
      actions = [
        "cloudfront:CreateInvalidation",
      ]
      resources = [
        local.preview_cloudfront_distribution_arn,
      ]
    },
    {
      effect = "Allow"
      actions = [
        "cloudfront:ListDistributions",
      ]
      resources = ["*"]
    }
  ]
}

resource "aws_iam_policy" "web_deploy_preview" {
  name   = "bearlyawake-web-deploy-preview"
  policy = module.web_deploy_preview_s3_policy_document.json
}

resource "aws_iam_role_policy_attachment" "web_deploy_preview_attach" {
  role       = aws_iam_role.web_deploy_preview.name
  policy_arn = aws_iam_policy.web_deploy_preview.arn
}
