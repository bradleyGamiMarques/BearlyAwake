resource "aws_lambda_function" "this" {
  function_name = var.function_name
  role          = var.lambda_execution_role_arn

  architectures = var.architectures
  description   = var.description
  memory_size   = var.memory_size
  package_type  = var.package_type
  publish       = var.publish
  region        = var.region

  # Runtime and handler only apply for Zip package_type
  runtime = var.runtime
  handler = var.handler

  # Optional Lambda layers
  layers = var.layers

  # Source code hash
  source_code_hash = var.source_code_hash

  filename = var.filename
  # Optional environment block
  dynamic "environment" {
    for_each = var.environment == null ? [] : [var.environment]

    content {
      variables = environment.value.variables
    }
  }

  # Optional dead letter config
  dynamic "dead_letter_config" {
    for_each = var.dead_letter_config == null ? [] : [var.dead_letter_config]

    content {
      target_arn = dead_letter_config.value.target_arn
    }
  }
  # Tags
  tags = var.tags
  # Timeout
  timeout = var.timeout
}
