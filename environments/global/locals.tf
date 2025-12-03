locals {
  tf_state_bucket_name            = "bearlyawake-tfstate-${var.aws_region}"
  github_org                      = "bradleyGamiMarques"
  github_repo                     = "BearlyAwake"
  preview_webapp_bucket_name      = "bearlyawake-webapp-preview-${var.aws_region}"
  dev_cloudfront_distribution_arn = "arn:aws:cloudfront::${data.aws_caller_identity.current.account_id}:distribution/${data.terraform_remote_state.dev.outputs.dev_cloudfront_distribution_id}"
}
