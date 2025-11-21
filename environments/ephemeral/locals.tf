locals {
  subdomain   = var.ephemeral_id
  fqdn        = "${local.subdomain}.${data.terraform_remote_state.global.outputs.root_domain_name}"
  environment = "ephemeral-${var.ephemeral_id}"
}

