# Route 53 alias: <subdomain>.bearlyawake.io -> CloudFront distribution
resource "aws_route53_record" "site_alias" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = local.fqdn
  type    = "A"

  alias {
    name                   = aws_cloudfront_distribution.web_app.domain_name
    zone_id                = aws_cloudfront_distribution.web_app.hosted_zone_id
    evaluate_target_health = false
  }
}
