# Customer-managed KMS key used to encrypt ECR image layers for the
# bearlyawake-about repository specifically. CMK over AWS-managed
# (aws/ecr) gives us:
#   - Kill-switch via disable_key (incident response)
#   - Per-key CloudTrail attribution
#   - Explicit key policy instead of the implicit AWS-managed one
# Separate key from bearlyawake-web so the two repos can be revoked
# independently — disabling one app's key doesn't affect the other.
resource "aws_kms_key" "ecr_about" {
  description             = "Encrypts ECR image layers for bearlyawake-about"
  deletion_window_in_days = 30
  enable_key_rotation     = true

  policy = data.aws_iam_policy_document.ecr_about_key.json

  tags = {
    Name        = "bearlyawake-about-ecr-key"
    Environment = "global"
    Project     = var.project_name
  }
}

resource "aws_kms_alias" "ecr_about" {
  name          = "alias/bearlyawake-about-ecr-key"
  target_key_id = aws_kms_key.ecr_about.key_id
}

# Key policy scoped to a single repository via kms:EncryptionContext.
# ECR sets {"aws:ecr:arn": "<repo arn>"} on every KMS call; requiring
# that context match means this key can only encrypt/decrypt layers
# for bearlyawake-about, not any other ECR repo in the account.
#
# Repo ARN is constructed manually rather than referenced from
# aws_ecr_repository.about — the repo points at this key, so referencing
# the repo here would create a circular dependency. The "bearlyawake-about"
# name is duplicated across this file and ecr_about.tf; rename in both.
data "aws_iam_policy_document" "ecr_about_key" {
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
  # KMS access transparently — but only for the bearlyawake-about repo,
  # enforced by the EncryptionContext condition.
  statement {
    sid    = "AllowUseForBearlyawakeAboutRepo"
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
      values   = ["arn:aws:ecr:${var.aws_region}:${data.aws_caller_identity.current.account_id}:repository/bearlyawake-about"]
    }
  }
}
