# For ephemeral environments the tfstate file will be stored in a key
# ephemeral/${ephemeral_id}/terraform.tfstate
# e.g. ephemeral/pr-123/terraform.tfstate

# Do not run terraform init against the ephemeral stack without specifying a different key
# terraform init \
# -backend-config="bucket=bearlyawake-tfstate-us-east-1" \
# -backend-config="key=ephemeral/local-dev/terraform.tfstate"
# -backend-config="region=us-east-1"

# By following this policy we reduce the risk of HTTP 409 errors.
terraform {
  required_version = "~> 1.14.1"
  backend "s3" {
    bucket = "bearlyawake-tfstate-us-east-1"
    key    = "ephemeral/terraform.tfstate" # Never used
    region = "us-east-1"
  }
}

