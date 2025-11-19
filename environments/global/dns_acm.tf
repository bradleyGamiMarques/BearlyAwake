# Look up existing hosted zone for root domain (e.g., bearlyawake.io)
data "aws_route53_zone" "primary" {
  name         = var.domain_name
  private_zone = false
}

# Wildcard + apex certificate for CloudFront, in us-east-1
resource "aws_acm_certificate" "site_cert" {
  domain_name = var.domain_name
  subject_alternative_names = [
    "*.${var.domain_name}",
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

locals {
  # Group validation options by record name, because ACM can emit
  # multiple domain_validation_options that share the same
  # resource_record_name (e.g. apex + wildcard).
  #
  # The inner "for ... : ... => dvo..." uses "..." to group duplicates
  # into a list. Then we take the first item in each list.
  cert_validation_records = {
    for record_name, dvos in {
      for dvo in aws_acm_certificate.site_cert.domain_validation_options :
      dvo.resource_record_name => dvo...
    } :
    record_name => {
      name   = record_name
      type   = dvos[0].resource_record_type
      record = dvos[0].resource_record_value
    }
  }
}

# DNS records for validating the certificate
resource "aws_route53_record" "site_cert_validation" {
  # Use the deduped map from locals
  for_each = local.cert_validation_records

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
