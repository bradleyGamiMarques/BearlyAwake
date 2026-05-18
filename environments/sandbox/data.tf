data "aws_route53_zone" "primary" {
  name         = var.root_domain_name
  private_zone = false
}

# Cert ARN pulled from global's state output (not the aws_acm_certificate
# data source with most_recent=true — that filter ties when two certs
# share a NotBefore date and silently returns the older one, which bit
# us during the *.sandbox.bearlyawake.io SAN migration).
data "terraform_remote_state" "global" {
  backend = "s3"
  config = {
    bucket = "bearlyawake-tfstate-us-east-1"
    key    = "global/terraform.tfstate"
    region = "us-east-1"
  }
}

# SES domain identity is provisioned in environments/global. The identity
# policy there permits any Cognito user pool in this account to send from it.
data "aws_ses_domain_identity" "bearlyawake" {
  domain = var.root_domain_name
}
