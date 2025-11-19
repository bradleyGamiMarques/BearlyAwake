# Look up existing hosted zone for bearlyawake.io in the root account
data "aws_route53_zone" "primary" {
  name         = var.domain_name
  private_zone = false
}

# Origin Access Control for S3 origin
resource "aws_cloudfront_origin_access_control" "web_app" {
  name                              = "${var.project_name}-web-app-oac"
  description                       = "OAC for ${var.project_name} web app"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

resource "aws_cloudfront_distribution" "web_app" {
  enabled             = true
  comment             = "${var.project_name} web app"
  default_root_object = "index.html"

  # dev.bearlyawake.io
  aliases = [var.site_domain_name]

  origin {
    domain_name              = aws_s3_bucket.web_app.bucket_regional_domain_name
    origin_id                = "s3-web-app-origin"
    origin_access_control_id = aws_cloudfront_origin_access_control.web_app.id
  }

  default_cache_behavior {
    target_origin_id       = "s3-web-app-origin"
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

  price_class = "PriceClass_100"

  tags = {
    Name        = "${var.project_name}-cloudfront"
    Environment = "dev"
  }
}

# Allow ONLY this CloudFront distribution to read objects from the bucket
resource "aws_s3_bucket_policy" "web_app" {
  bucket = aws_s3_bucket.web_app.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid    = "AllowCloudFrontRead"
        Effect = "Allow"
        Principal = {
          Service = "cloudfront.amazonaws.com"
        }
        Action   = ["s3:GetObject"]
        Resource = "${aws_s3_bucket.web_app.arn}/*"
        Condition = {
          StringEquals = {
            "AWS:SourceArn" = aws_cloudfront_distribution.web_app.arn
          }
        }
      }
    ]
  })
}

# Route 53 alias: dev.bearlyawake.io -> CloudFront distribution
resource "aws_route53_record" "site_alias" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = var.site_domain_name
  type    = "A"

  alias {
    name                   = aws_cloudfront_distribution.web_app.domain_name
    zone_id                = aws_cloudfront_distribution.web_app.hosted_zone_id
    evaluate_target_health = false
  }
}

