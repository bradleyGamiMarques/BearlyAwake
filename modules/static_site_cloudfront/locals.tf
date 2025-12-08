locals {
  # CloudFront aliases:
  # One alias per environment or per-pr ephemeral
  aliases = [local.fqdn] # Base FQDN:

  # Ensure the API path pattern always starts with "/"
  api_path_pattern_normalized = substr(var.api_path_pattern, 0, 1) == "/" ? var.api_path_pattern : "/${var.api_path_pattern}"

  # Base FQDN:
  # - subdomain == ""      -> bearlyawake.io
  # - subdomain == "dev"   -> dev.bearlyawake.io
  # - subdomain == "pr-123.preview" -> pr-123.preview.bearlyawake.io
  fqdn                     = var.subdomain == "" ? var.root_domain_name : "${var.subdomain}.${var.root_domain_name}"
  origin_access_control_id = var.create_origin_access_control ? aws_cloudfront_origin_access_control.web_app[0].id : var.origin_access_control_id
  # Route53 record name
  route53_name = local.fqdn
}

