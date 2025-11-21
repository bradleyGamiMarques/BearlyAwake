data "terraform_remote_state" "dev" {
  backend = "s3"
  config = {
    bucket = "bearlyawake-tfstate-us-east-1"
    key    = "dev/terraform.tfstate"
    region = "us-east-1"
  }
}

