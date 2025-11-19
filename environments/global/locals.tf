locals {
  tf_state_bucket_name   = "bearlyawake-tfstate-${var.aws_region}"
  github_org             = "bradleyGamiMarques"
  github_repo            = "BearlyAwake"
  dev_webapp_bucket_name = "bearlyawake-webapp-${var.dev_environment}-${var.aws_region}"
}
