# SES domain identity is provisioned in environments/global. The identity
# policy there permits any Cognito user pool in this account to send from it.
data "aws_ses_domain_identity" "bearlyawake" {
  domain = var.root_domain_name
}
