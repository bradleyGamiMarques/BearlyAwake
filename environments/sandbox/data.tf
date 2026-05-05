data "aws_route53_zone" "primary" {
  name         = var.root_domain_name
  private_zone = false
}

# Wildcard cert *.bearlyawake.io is provisioned in environments/global.
# Look it up here so sandbox state stays decoupled from global state.
data "aws_acm_certificate" "site_cert" {
  domain      = var.root_domain_name
  statuses    = ["ISSUED"]
  most_recent = true
}

# SES domain identity is provisioned in environments/global. The identity
# policy there permits any Cognito user pool in this account to send from it.
data "aws_ses_domain_identity" "bearlyawake" {
  domain = var.root_domain_name
}
