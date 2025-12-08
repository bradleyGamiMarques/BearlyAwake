resource "aws_cloudfront_origin_access_control" "web_app" {
  count = var.create_origin_access_control ? 1 : 0

  name                              = "${var.project_name}-${var.environment}-web-app-oac"
  description                       = "OAC for ${var.project_name} ${var.environment} web app"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}
