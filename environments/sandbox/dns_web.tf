# DNS alias for the public web URL. Points sandbox.bearlyawake.io at
# the CloudFront distribution; Route53 alias records resolve to whatever
# IPs CloudFront's edge is currently using without us paying per query.
#
# Z2FDTNDATAQYW2 is the static hosted-zone ID for ALL CloudFront
# distributions globally — documented by AWS, never changes.
resource "aws_route53_record" "web" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = local.web_domain_name
  type    = "A"

  alias {
    name                   = aws_cloudfront_distribution.web.domain_name
    zone_id                = "Z2FDTNDATAQYW2"
    evaluate_target_health = false
  }
}

resource "aws_route53_record" "web_aaaa" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = local.web_domain_name
  type    = "AAAA"

  alias {
    name                   = aws_cloudfront_distribution.web.domain_name
    zone_id                = "Z2FDTNDATAQYW2"
    evaluate_target_health = false
  }
}
