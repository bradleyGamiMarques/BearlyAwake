# Trust policy: allow Lambda to assume the role
module "lambda_exec_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect  = "Allow"
      actions = ["sts:AssumeRole"]
      principals = [
        {
          type        = "Service"
          identifiers = ["lambda.amazonaws.com"]
        }
      ]
    }
  ]
}

# NOTE: When creating a lambda using the /modules/lambda module you must place
# the ARN for that lambda in the resources list below. 
# Otherwise the Lambda service will not be able to call your lambda function.
module "invoke_lambda_policy_document_hello_world" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect = "Allow"
      actions = [
        "lambda:InvokeFunction",
      ]
      resources = [module.hello_world_lambda_ephemeral.arn]
    }
  ]
}

# Role policy: allow the role to invoke the hello_world lambda function
resource "aws_iam_role_policy" "invoke_lambda_hello_world" {
  name   = "bearlyawake-ephemeral-${var.ephemeral_id}-invoke_lambda_hello_world"
  role   = aws_iam_role.lambda_exec_hello_world.name
  policy = module.invoke_lambda_policy_document_hello_world.json
}
