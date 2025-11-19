output "wildcard_certificate_arn" {
  description = "ARN of the validated ACM certificate for bearlyawake.io and *.bearlyawake.io"
  value       = aws_acm_certificate_validation.site_cert.certificate_arn
}

output "hosted_zone_id" {
  description = "Route 53 hosted zone ID for the root domain."
  value       = data.aws_route53_zone.primary.zone_id
}
