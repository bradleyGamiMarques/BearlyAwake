# Single ECR repository for the apps/about Next.js container. Lives in
# environments/global so the same image SHA can be promoted across envs
# in the future (sandbox today, staging/prod when they exist) rather
# than rebuilding per-env. Encryption key lives in kms_ecr_about.tf and
# is scoped via EncryptionContext to only this repo.
resource "aws_ecr_repository" "about" {
  name = "bearlyawake-about"

  # IMMUTABLE: once a tag is pushed it can't be overwritten. Pairs with
  # the SHA-only tagging in `make push-about` so deploys are reproducible
  # and rollback is just pinning ECS to an older SHA.
  image_tag_mutability = "IMMUTABLE"

  image_scanning_configuration {
    scan_on_push = true
  }

  encryption_configuration {
    encryption_type = "KMS"
    kms_key         = aws_kms_key.ecr_about.arn
  }

  tags = {
    Name        = "bearlyawake-about"
    Environment = "global"
    Project     = var.project_name
  }
}

# Keep the registry bounded. Untagged images are stale build artifacts
# from interrupted pushes — gone after a day. Tagged images cap at 20,
# enough recent SHAs to roll back through but bounded so we don't pay
# for unbounded storage. Rules fire in priority order; rule 1 prunes
# untagged before rule 2 counts everything.
resource "aws_ecr_lifecycle_policy" "about" {
  repository = aws_ecr_repository.about.name

  policy = jsonencode({
    rules = [
      {
        rulePriority = 1
        description  = "Delete untagged images after 1 day"
        selection = {
          tagStatus   = "untagged"
          countType   = "sinceImagePushed"
          countUnit   = "days"
          countNumber = 1
        }
        action = { type = "expire" }
      },
      {
        rulePriority = 2
        description  = "Keep last 20 tagged images"
        selection = {
          tagStatus   = "any"
          countType   = "imageCountMoreThan"
          countNumber = 20
        }
        action = { type = "expire" }
      }
    ]
  })
}
