locals {
  bucket_name              = "bearlyawake-webapp-${var.environment}-${var.aws_region}"
  github_oidc_provider_arn = data.terraform_remote_state.global.outputs.aws_iam_openid_connect_provider_github_arn
  github_org               = "bradleyGamiMarques"
  github_repo              = "BearlyAwake"
}

