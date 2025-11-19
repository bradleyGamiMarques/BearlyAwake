# S3 bucket for this ephemeral environment's static assets
resource "aws_s3_bucket" "web_app" {
  bucket = local.bucket_name

  force_destroy = true

  tags = {
    Name       = "${var.project_name}-${local.environment}-bucket"
    Enviroment = local.environment
    Ephemeral  = "true"
    ManagedBy  = "terraform"
  }
}
resource "aws_s3_bucket_ownership_controls" "web_app" {
  bucket = aws_s3_bucket.web_app.id

  rule {
    object_ownership = "BucketOwnerEnforced"
  }
}

resource "aws_s3_bucket_public_access_block" "web_app" {
  bucket = aws_s3_bucket.web_app.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_server_side_encryption_configuration" "web_app" {
  bucket = aws_s3_bucket.web_app.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}
