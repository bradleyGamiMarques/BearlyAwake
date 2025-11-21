resource "aws_s3_bucket" "tf_state" {
  bucket = local.tf_state_bucket_name

  tags = {
    Name      = local.tf_state_bucket_name
    ManagedBy = "terraform"
  }
}

resource "aws_s3_bucket_versioning" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  versioning_configuration {
    status = "Enabled"
  }
}
resource "aws_s3_bucket_ownership_controls" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  rule {
    object_ownership = "BucketOwnerPreferred"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

resource "aws_s3_bucket_public_access_block" "tf_state" {
  bucket = aws_s3_bucket.tf_state.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket" "preview_web_app" {
  bucket        = "bearlyawake-webapp-preview-${var.aws_region}"
  force_destroy = true

  tags = {
    Name        = "${var.project_name}-preview-web-app"
    Environment = "preview"
    Ephemeral   = "false"
    ManagedBy   = "terraform"
  }
}

resource "aws_s3_bucket_ownership_controls" "preview_web_app" {
  bucket = aws_s3_bucket.preview_web_app.id

  rule {
    object_ownership = "BucketOwnerPreferred"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "preview_web_app" {
  bucket = aws_s3_bucket.preview_web_app.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

resource "aws_s3_bucket_public_access_block" "preview_web_app" {
  bucket = aws_s3_bucket.preview_web_app.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

