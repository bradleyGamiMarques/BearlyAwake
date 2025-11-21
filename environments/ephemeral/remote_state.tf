data "terraform_remote_state" "global" {
  backend = "s3"

  config = {
    bucket = "bearlyawake-tfstate-${var.aws_region}"
    key    = "global/terraform.tfstate"
    region = "us-east-1"
  }
}

