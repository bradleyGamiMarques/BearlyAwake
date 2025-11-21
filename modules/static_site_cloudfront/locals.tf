locals {
  # Base FQDN:
  # - subdomain == ""      -> bearlyawake.io
  # - subdomain == "dev"   -> dev.bearlyawake.io
  # - subdomain == "preview" -> preview.bearlyawake.io (used only internally)
  fqdn = var.subdomain == "" ? var.root_domain_name : "${var.subdomain}.${var.root_domain_name}"

  # CloudFront aliases:
  # - For preview "environment": only wildcard (*.preview.bearlyawake.io)
  # - For others: a single host (bearlyawake.io, dev.bearlyawake.io, etc.)
  aliases = var.subdomain == "preview" ? ["*.preview.${var.root_domain_name}"] : [local.fqdn]

  # Route53 record name:
  # - For preview: wildcard (*.preview.bearlyawake.io)
  # - For others: fqdn (bearlyawake.io, dev.bearlyawake.io, etc.)
  route53_name = var.subdomain == "preview" ? "*.preview.${var.root_domain_name}" : local.fqdn
}

