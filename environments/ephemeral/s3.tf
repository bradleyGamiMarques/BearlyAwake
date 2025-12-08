resource "aws_s3_bucket" "web_app_ephemeral" {
  bucket        = local.bucket_name_ephemeral
  force_destroy = true

  tags = {
    Name        = local.bucket_name_ephemeral
    Environment = "preview"
    Ephemeral   = "false"
    ManagedBy   = "terraform"
  }
}

resource "aws_s3_bucket_ownership_controls" "web_app_ephemeral" {
  bucket = aws_s3_bucket.web_app_ephemeral.id

  rule {
    object_ownership = "BucketOwnerPreferred"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "web_app_ephemeral" {
  bucket = aws_s3_bucket.web_app_ephemeral.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

resource "aws_s3_bucket_public_access_block" "web_app_ephemeral" {
  bucket = aws_s3_bucket.web_app_ephemeral.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

