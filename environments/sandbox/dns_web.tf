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

# Friendly DNS that resolves directly to the ALB. CloudFront uses this
# (not the auto-generated ALB DNS) as its origin domain so the TLS
# handshake to the ALB validates the wildcard cert's hostname against
# the request host. Required for prod-grade CN validation; previously
# CloudFront skipped the CN check because the ALB's *.elb.amazonaws.com
# DNS isn't covered by our *.bearlyawake.io cert.
#
# Two records (A + AAAA) since the ALB is dual-stack.
resource "aws_route53_record" "web_origin" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = local.web_origin_domain_name
  type    = "A"

  alias {
    name                   = aws_lb.web.dns_name
    zone_id                = aws_lb.web.zone_id
    evaluate_target_health = true
  }
}

resource "aws_route53_record" "web_origin_aaaa" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = local.web_origin_domain_name
  type    = "AAAA"

  alias {
    name                   = aws_lb.web.dns_name
    zone_id                = aws_lb.web.zone_id
    evaluate_target_health = true
  }
}
