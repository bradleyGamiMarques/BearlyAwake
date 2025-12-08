# resource "aws_cloudfront_function" "ephemeral_prefix" {
#   count = var.subdomain == "preview" ? 1 : 0
#
#   name    = "${var.project_name}-${var.environment}-prefix"
#   runtime = "cloudfront-js-1.0"
#   comment = "Rewrite URIs for PR preview subdomains to /pr-<id>/..."
#   publish = true
#
#   code = file("${path.module}/cloudfront_router_preview.js")
# }

resource "aws_cloudfront_distribution" "web_app" {
  enabled             = true
  comment             = "${var.project_name} ${var.environment} web app"
  default_root_object = "index.html"

  # e.g. dev.bearlyawake.io, pr-123.preview.bearlyawake.io
  aliases = local.aliases

  origin {
    domain_name              = var.bucket_regional_domain_name
    origin_id                = "s3-${var.environment}-web-app-origin"
    origin_access_control_id = local.origin_access_control_id
  }

  # Optional API Gateway origin
  dynamic "origin" {
    for_each = var.api_enabled ? [1] : []
    content {
      domain_name = var.api_execute_domain_name
      origin_id   = "api-gateway-origin"

      custom_origin_config {
        origin_protocol_policy = "https-only"
        http_port              = 80
        https_port             = 443
        origin_ssl_protocols   = ["TLSv1.2"]
      }
    }
  }

  default_cache_behavior {
    target_origin_id       = "s3-${var.environment}-web-app-origin"
    viewer_protocol_policy = "redirect-to-https"

    allowed_methods = ["GET", "HEAD"]
    cached_methods  = ["GET", "HEAD"]

    forwarded_values {
      query_string = false

      cookies {
        forward = "none"
      }
    }
  }
  # /api/* behavior to send traffic to API Gateway
  dynamic "ordered_cache_behavior" {
    for_each = var.api_enabled ? [1] : []
    content {
      path_pattern     = "local.api_path_pattern_normalized"
      target_origin_id = "api-gateway-origin"

      viewer_protocol_policy = "redirect-to-https"
      compress               = true

      allowed_methods = ["GET", "HEAD", "OPTIONS", "PUT", "POST", "PATCH", "DELETE"]
      cached_methods  = ["GET", "HEAD", "OPTIONS"]

      forwarded_values {
        query_string = true

        # Forward CORS-related headers
        headers = [
          "Origin",
          "Access-Control-Request-Method",
          "Access-Control-Request-Headers",
          "Authorization",
        ]

        cookies {
          forward = "none"
        }
      }

      min_ttl     = 0
      default_ttl = 0
      max_ttl     = 0

      # Optional CloudFront Function for /api routing (viewer-request)
      dynamic "function_association" {
        for_each = var.aws_cloudfront_function_arn != "" ? [1] : []
        content {
          event_type   = "viewer-request"
          function_arn = var.aws_cloudfront_function_arn
        }
      }
    }
  }


  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    acm_certificate_arn      = var.acm_certificate_arn
    ssl_support_method       = "sni-only"
    minimum_protocol_version = "TLSv1.2_2021"
  }

  price_class = var.price_class

  tags = {
    Name        = "${var.project_name}-${var.environment}-cloudfront"
    Environment = var.environment
  }
}

# Allow ONLY this CloudFront distribution to read objects from the bucket
module "web_app_bucket_policy_document" {
  source = "../iam_policy_document"

  statements = [
    {
      effect    = "Allow"
      actions   = ["s3:GetObject"]
      resources = ["${var.bucket_arn}/*"]

      principals = [
        {
          type        = "Service"
          identifiers = ["cloudfront.amazonaws.com"]
        }
      ]

      conditions = [
        {
          test     = "StringEquals"
          variable = "AWS:SourceArn"
          values   = [aws_cloudfront_distribution.web_app.arn]
        }
      ]
    }
  ]
}

resource "aws_s3_bucket_policy" "web_app" {
  bucket = var.bucket_name
  policy = module.web_app_bucket_policy_document.json
}
