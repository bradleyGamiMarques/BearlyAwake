locals {
  api_gateway_name      = "bearlyawake-ephemeral-${var.ephemeral_id}-api"
  bucket_name_ephemeral = "bearlyawake-web-app-ephemeral-${var.ephemeral_id}-${var.aws_region}"
  environment           = "ephemeral-${var.ephemeral_id}"
  fqdn                  = "${local.subdomain}.${data.terraform_remote_state.global.outputs.root_domain_name}"
  hello_world_zip_path  = "${path.root}/dist/lambda/hello-world/bootstrap.zip"
  subdomain             = "${var.ephemeral_id}.preview"
}
