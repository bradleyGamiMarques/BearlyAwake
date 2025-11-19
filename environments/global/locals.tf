locals {
  tf_state_bucket_name            = "bearlyawake-tfstate-${var.aws_region}"
  github_org                      = "bradleyGamiMarques"
  github_repo                     = "BearlyAwake"
  dev_webapp_bucket_name          = "bearlyawake-webapp-${var.dev_environment}-${var.aws_region}"
  dev_cloudfront_distribution_arn = "arn:aws:cloudfront::${data.aws_caller_identity.current.account_id}:distribution/${var.dev_cloudfront_distribution_id}"
}
