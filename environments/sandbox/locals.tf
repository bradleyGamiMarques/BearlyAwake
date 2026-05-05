locals {
  name_prefix = "bearlyawake-${var.environment_name}"

  common_tags = {
    ManagedBy   = "terraform"
    Environment = var.environment_name
    Project     = var.project_name
  }
}
