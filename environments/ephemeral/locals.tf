locals {
  bucket_name = "bearlyawake-webapp-ephemeral-${var.ephemeral_id}-${var.aws_region}"
  subdomain   = var.ephemeral_id
  fqdn        = "${local.subdomain}.${var.root_domain_name}"
  environment = "ephemeral-${var.ephemeral_id}"
}

