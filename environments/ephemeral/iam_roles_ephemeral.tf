# IAM role with permissions to execute the hello_world lambda
resource "aws_iam_role" "lambda_exec_hello_world" {
  name               = "bearlyawake-ephemeral-${var.ephemeral_id}-lambda-exec-hello-world"
  assume_role_policy = module.lambda_exec_policy_document.json
}
