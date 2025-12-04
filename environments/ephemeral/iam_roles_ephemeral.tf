# IAM role with permissions to execute the hello_world lambda
resource "aws_iam_role" "lambda_exec_hello_world" {
  name               = "bearlyawake-ephemeral-pr-${var.ephemeral_id}-lambda-exec-hello-world"
  assume_role_policy = module.lambda_exec_policy_document.json
}

# IAM role used to deploy static resources to S3
resource "aws_iam_role" "web_deploy_ephemeral" {
  name               = "bearlyawake-web-deploy-ephemeral"
  assume_role_policy = data.terraform_remote_state.global.outputs.assume_role_with_web_identity_policy_document_json
  tags = {
    ManagedBy   = "terraform"
    Environment = "ephemeral"
    Purpose     = "web-app-deploy-ephemeral"
  }
}
