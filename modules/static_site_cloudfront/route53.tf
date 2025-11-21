# Route 53 alias record -> CloudFront distribution
resource "aws_route53_record" "site_alias" {
  zone_id = data.aws_route53_zone.primary.zone_id

  # For preview env:
  #   name = "*.preview.bearlyawake.io"
  # For others:
  #   name = bearlyawake.io, dev.bearlyawake.io, etc.
  name = local.route53_name

  type = "A"

  alias {
    name                   = aws_cloudfront_distribution.web_app.domain_name
    zone_id                = aws_cloudfront_distribution.web_app.hosted_zone_id
    evaluate_target_health = false
  }
}
