# Customer-managed KMS key used to encrypt ECR image layers for the
# bearlyawake-web repository specifically. CMK over AWS-managed
# (aws/ecr) gives us:
#   - Kill-switch via disable_key (incident response)
#   - Per-key CloudTrail attribution
#   - Explicit key policy instead of the implicit AWS-managed one
# At ~9K KMS API calls/month for sandbox traffic we stay in the free
# tier; the only line-item is $1/mo for the key itself.
resource "aws_kms_key" "ecr_web" {
  description             = "Encrypts ECR image layers for bearlyawake-web"
  deletion_window_in_days = 30
  enable_key_rotation     = true

  policy = data.aws_iam_policy_document.ecr_web_key.json

  tags = {
    Name        = "bearlyawake-web-ecr-key"
    Environment = "global"
    Project     = var.project_name
  }
}

resource "aws_kms_alias" "ecr_web" {
  name          = "alias/bearlyawake-web-ecr-key"
  target_key_id = aws_kms_key.ecr_web.key_id
}

# Key policy scoped to a single repository via kms:EncryptionContext.
# ECR sets {"aws:ecr:arn": "<repo arn>"} on every KMS call; requiring
# that context match means this key can only encrypt/decrypt layers
# for bearlyawake-web, not any other ECR repo in the account.
#
# Repo ARN is constructed manually rather than referenced from
# aws_ecr_repository.web — the repo points at this key, so referencing
# the repo here would create a circular dependency. The "bearlyawake-web"
# name is duplicated across this file and ecr_web.tf; rename in both.
data "aws_iam_policy_document" "ecr_web_key" {
  # Root-account admin. Standard KMS pattern — without this, even the
  # account owner loses access if the key policy ever gets misconfigured.
  statement {
    sid    = "EnableIAMUserPermissions"
    effect = "Allow"
    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.current.account_id}:root"]
    }
    actions   = ["kms:*"]
    resources = ["*"]
  }

  # Any IAM principal with ECR access in this account gets the matching
  # KMS access transparently — but only for the bearlyawake-web repo,
  # enforced by the EncryptionContext condition.
  statement {
    sid    = "AllowUseForBearlyawakeWebRepo"
    effect = "Allow"
    principals {
      type        = "AWS"
      identifiers = ["*"]
    }
    actions = [
      "kms:Encrypt",
      "kms:Decrypt",
      "kms:ReEncrypt*",
      "kms:GenerateDataKey*",
      "kms:DescribeKey",
    ]
    resources = ["*"]
    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["ecr.${var.aws_region}.amazonaws.com"]
    }
    condition {
      test     = "StringEquals"
      variable = "kms:CallerAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }
    condition {
      test     = "StringEquals"
      variable = "kms:EncryptionContext:aws:ecr:arn"
      values   = ["arn:aws:ecr:${var.aws_region}:${data.aws_caller_identity.current.account_id}:repository/bearlyawake-web"]
    }
  }
}
