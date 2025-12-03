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
  name   = "bearlyawake-ephemeral-pr-${var.ephemeral_id}-invoke_lambda_hello_world"
  role   = aws_iam_role.lambda_exec_hello_world.id
  policy = module.invoke_lambda_policy_document_hello_world.json
}


# Permissions policy: allow deploying static content to S3 and
# creating CloudFront invalidations
module "web_deploy_ephemeral_s3_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect = "Allow"
      actions = [
        "s3:ListBucket",
        "s3:PutObject",
        "s3:DeleteObject",
        "s3:AbortMultipartUpload",
      ]
      resources = [
        # Bucket itself (needed for ListBucket)
        "arn:aws:s3:::${local.webapp_bucket_name_ephemeral}",

        # Objects in the bucket (needed for Put/Delete/Abort)
        "arn:aws:s3:::${local.webapp_bucket_name_ephemeral}/*",
      ]
    },
    {
      effect = "Allow"
      actions = [
        "cloudfront:CreateInvalidation",
      ]
      resources = [
        local.cloudfront_distribution_arn_ephemeral,
      ]
    },
    {
      effect = "Allow"
      actions = [
        "cloudfront:ListDistributions",
      ]
      resources = ["*"]
    }
  ]
}

resource "aws_iam_policy" "web_deploy_ephemeral" {
  name   = "bearlyawake-web-deploy-preview"
  policy = module.web_deploy_ephemeral_s3_policy_document.json
}

resource "aws_iam_role_policy_attachment" "web_deploy_ephemeral_attach" {
  role       = aws_iam_role.web_deploy_ephemeral.name
  policy_arn = aws_iam_policy.web_deploy_ephemeral.arn
}
