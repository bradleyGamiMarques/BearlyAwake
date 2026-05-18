# Look up existing hosted zone for root domain (e.g., bearlyawake.io)
data "aws_route53_zone" "primary" {
  name         = var.root_domain_name
  private_zone = false
}

# Wildcard + apex certificate for CloudFront, in us-east-1
resource "aws_acm_certificate" "site_cert" {
  domain_name = var.root_domain_name
  subject_alternative_names = [
    "*.${var.root_domain_name}",         # *.bearlyawake.io
    "*.preview.${var.root_domain_name}", # *.preview.bearlyawake.io
    "*.about.${var.root_domain_name}",   # *.about.bearlyawake.io
    "*.api.${var.root_domain_name}",     # *.api.bearlyawake.io (sandbox/staging/etc.)
    "*.sandbox.${var.root_domain_name}", # *.sandbox.bearlyawake.io (internal subdomains like origin.sandbox.*)
  ]

  validation_method = "DNS"
  lifecycle {
    create_before_destroy = true
  }

  tags = {
    Name        = "${var.project_name}-cert"
    Environment = "global"
  }
}

# DNS records for validating the certificate
resource "aws_route53_record" "site_cert_validation" {
  # Build a map keyed by domain_name; each value has the DNS record info
  for_each = {
    for dvo in aws_acm_certificate.site_cert.domain_validation_options :
    dvo.domain_name => {
      name   = dvo.resource_record_name
      type   = dvo.resource_record_type
      record = dvo.resource_record_value
    }
  }

  zone_id = data.aws_route53_zone.primary.zone_id
  name    = each.value.name
  type    = each.value.type
  ttl     = 60
  records = [each.value.record]

  # If a record with this name already exists (from a previous cert),
  # allow Terraform to update it.
  allow_overwrite = true
}
resource "aws_acm_certificate_validation" "site_cert" {
  certificate_arn         = aws_acm_certificate.site_cert.arn
  validation_record_fqdns = [for r in aws_route53_record.site_cert_validation : r.fqdn]
}

# Exposed for cross-state lookup by sandbox/staging/prod, which need
# the cert ARN explicitly rather than guessing via aws_acm_certificate
# data source + most_recent — that data source's tie-break is unstable
# when two issued certs share the same NotBefore date.
output "site_cert_arn" {
  description = "ARN of the current wildcard ACM cert. Consumed by per-env Terraform via terraform_remote_state."
  value       = aws_acm_certificate.site_cert.arn
}
