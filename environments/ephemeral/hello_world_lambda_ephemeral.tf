module "hello_world_lambda_ephemeral" {
  source = "../../modules/lambda"

  # Required
  function_name             = "bearlyawake-ephemeral-${var.ephemeral_id}-hello-world"
  lambda_execution_role_arn = aws_iam_role.lambda_exec_hello_world.arn

  # Required for Zip package type 
  filename         = local.hello_world_zip_path
  source_code_hash = fileexists(local.hello_world_zip_path) ? filebase64sha256(local.hello_world_zip_path) : null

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
      ALLOWED_ORIGIN = "https://${var.ephemeral_id}.preview.bearlyawake.io"
    }
  }
  tags = {
    ManagedBy   = "terraform"
    Environment = local.environment
    Ephemeral   = "true"
    Name        = "bearlyawake-ephemeral-${var.ephemeral_id}-hello-world"
  }
}
