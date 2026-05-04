terraform {
  backend "s3" {
    bucket = "bearlyawake-tfstate-us-east-1"
    key    = "pre-production/terraform.tfstate"
    region = "us-east-1"
  }
}
