# AWS-managed CloudFront cache + origin request policies. Using managed
# IDs (looked up by name) over hardcoded IDs so the relationship is
# obvious in the plan output.
data "aws_cloudfront_cache_policy" "caching_disabled" {
  name = "Managed-CachingDisabled"
}

data "aws_cloudfront_cache_policy" "caching_optimized" {
  name = "Managed-CachingOptimized"
}

data "aws_cloudfront_origin_request_policy" "all_viewer" {
  name = "Managed-AllViewer"
}

# CloudFront in front of the ALB. Two cache behaviors:
#   - default: dynamic (no cache, all viewer headers/cookies forwarded)
#   - /_next/static/*: long cache (Next emits content-hashed filenames)
# Both behaviors are required ("redirect-to-https") so any plain-HTTP
# request bounces to HTTPS before touching the origin.
resource "aws_cloudfront_distribution" "web" {
  enabled         = true
  is_ipv6_enabled = true
  http_version    = "http2and3"
  price_class     = "PriceClass_100"
  comment         = "${local.name_prefix}-web"
  aliases         = [local.web_domain_name]

  origin {
    domain_name = local.web_origin_domain_name
    origin_id   = "alb-web"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  # Default behavior: dynamic content (page renders, /api/*, server
  # actions). Forwards everything to origin, caches nothing.
  default_cache_behavior {
    target_origin_id         = "alb-web"
    viewer_protocol_policy   = "redirect-to-https"
    allowed_methods          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
    cached_methods           = ["GET", "HEAD"]
    compress                 = true
    cache_policy_id          = data.aws_cloudfront_cache_policy.caching_disabled.id
    origin_request_policy_id = data.aws_cloudfront_origin_request_policy.all_viewer.id
  }

  # Static chunks: Next.js emits content-hashed filenames and sets
  # Cache-Control: immutable, so safe to cache for up to a year. The
  # CachingOptimized policy honors the origin's Cache-Control.
  ordered_cache_behavior {
    path_pattern             = "/_next/static/*"
    target_origin_id         = "alb-web"
    viewer_protocol_policy   = "redirect-to-https"
    allowed_methods          = ["GET", "HEAD"]
    cached_methods           = ["GET", "HEAD"]
    compress                 = true
    cache_policy_id          = data.aws_cloudfront_cache_policy.caching_optimized.id
    origin_request_policy_id = data.aws_cloudfront_origin_request_policy.all_viewer.id
  }

  viewer_certificate {
    acm_certificate_arn      = data.terraform_remote_state.global.outputs.site_cert_arn
    ssl_support_method       = "sni-only"
    minimum_protocol_version = "TLSv1.2_2021"
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web-cf"
  })
}
