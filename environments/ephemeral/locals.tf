locals {
  env_id      = var.ephemeral_id
  bucket_name = "${var.project_name}-webapp-ephemeral-${local.env_id}-${var.aws_region}"
  subdomain   = local.env_id
  environment = "ephemeral-${local.env_id}"
  fqdn        = "${local.subdomain}.${var.root_domain_name}"
}
