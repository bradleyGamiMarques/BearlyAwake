# Look up the web ECR CMK from environments/global so we can grant the
# task execution role decrypt access. Cross-state lookup via the alias
# (stable name) rather than reaching into global's state directly.
data "aws_kms_alias" "ecr_web" {
  name = "alias/bearlyawake-web-ecr-key"
}

# Trust policy for the task execution role.
data "aws_iam_policy_document" "ecs_tasks_assume" {
  statement {
    effect = "Allow"
    principals {
      type        = "Service"
      identifiers = ["ecs-tasks.amazonaws.com"]
    }
    actions = ["sts:AssumeRole"]
  }
}

# Task EXECUTION role: used by the ECS agent at task launch to pull
# images, write logs, and fetch secrets. The web app doesn't make any
# AWS SDK calls itself, so no task role (task_role_arn omitted in the
# task definition) — the running container has no AWS credentials.
# Add a task role later if the app needs to call AWS APIs directly.
resource "aws_iam_role" "web_task_execution" {
  name               = "${local.name_prefix}-web-task-execution"
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_assume.json

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web-task-execution"
  })
}

# AWS-managed policy: ECR pull (GetAuthorizationToken, BatchGetImage,
# GetDownloadUrlForLayer) + basic CloudWatch logs (CreateLogStream,
# PutLogEvents). Standard for any Fargate task.
resource "aws_iam_role_policy_attachment" "web_task_execution_managed" {
  role       = aws_iam_role.web_task_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

# KMS decrypt on the web ECR CMK so the task can pull the encrypted
# image. The key's own policy already restricts callers via
# kms:ViaService and kms:EncryptionContext; this just grants the role
# permission to make the call.
data "aws_iam_policy_document" "web_task_execution_kms" {
  statement {
    effect    = "Allow"
    actions   = ["kms:Decrypt"]
    resources = [data.aws_kms_alias.ecr_web.target_key_arn]
  }
}

resource "aws_iam_policy" "web_task_execution_kms" {
  name        = "${local.name_prefix}-web-task-execution-kms"
  description = "Decrypt the web ECR CMK at image pull time"
  policy      = data.aws_iam_policy_document.web_task_execution_kms.json
}

resource "aws_iam_role_policy_attachment" "web_task_execution_kms" {
  role       = aws_iam_role.web_task_execution.name
  policy_arn = aws_iam_policy.web_task_execution_kms.arn
}
