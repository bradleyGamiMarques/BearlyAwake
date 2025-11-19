resource "aws_s3_bucket" "web_app" {
  bucket        = local.bucket_name
  force_destroy = true

  tags = {
    Name        = "${var.project_name}-web-app"
    Environment = "dev"
  }
}

resource "aws_s3_bucket_ownership_controls" "web_app" {
  bucket = aws_s3_bucket.web_app.id

  rule {
    object_ownership = "BucketOwnerPreferred"
  }
}

resource "aws_s3_bucket_public_access_block" "web_app" {
  bucket = aws_s3_bucket.web_app.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}
