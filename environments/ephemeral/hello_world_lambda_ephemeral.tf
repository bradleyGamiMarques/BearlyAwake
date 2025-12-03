module "hello_world_lambda_ephemeral" {
  source = "../../modules/lambda"

  # Required
  function_name             = "bearlyawake-ephemeral-pr-${var.ephemeral_id}-hello-world"
  lambda_execution_role_arn = aws_iam_role.lambda_exec_hello_world.arn

  # Required for Zip package type 
  filename         = "${path.root}/dist/lambda/hello-world/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.root}/dist/lambda/hello-world/bootstrap.zip")

  # Optional settings
  architectures = ["arm64"]
  runtime       = "provided.al2023"
  handler       = "bootstrap"
  memory_size   = 128
  timeout       = 3
  publish       = false
  region        = "us-west-1"

  # Optional environment variables
  environment = {
    variables = {
      ALLOWED_ORIGIN = "https://pr-${var.ephemeral_id}.preview.bearlyawake.io"
    }
  }
}
