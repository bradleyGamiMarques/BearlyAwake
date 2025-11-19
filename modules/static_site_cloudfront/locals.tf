locals {
  # Fully qualified domain name for this site, e.g. "dev.bearlyawake.io" or "pr-123.bearlyawake.io"
  fqdn = "${var.subdomain}.${var.root_domain_name}"
}

