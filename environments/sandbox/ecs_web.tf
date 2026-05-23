# Look up the web ECR repository created in environments/global.
data "aws_ecr_repository" "web" {
  name = "bearlyawake-web"
}

# Standalone cluster for sandbox. Single cluster covers all
# Fargate services in this env (just web today; about later).
resource "aws_ecs_cluster" "main" {
  name = "${local.name_prefix}-cluster"

  setting {
    name  = "containerInsights"
    value = "enabled"
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-cluster"
  })
}

# Web task logs. 30-day retention is a sandbox balance between cost and
# debug runway. Encryption deferred to a follow-up PR (one shared CMK
# for all CloudWatch log groups in the account, $1/mo).
resource "aws_cloudwatch_log_group" "web" {
  name              = "/${local.name_prefix}/web"
  retention_in_days = 30

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web"
  })
}

# Web task definition. ARM64 Fargate, image pinned to var.web_image_tag
# (set by `make sandbox-apply` to the current git short SHA). Runs on a
# new revision every apply when the tag changes — ECS service rolls
# tasks one at a time per the deployment_configuration below.
resource "aws_ecs_task_definition" "web" {
  family                   = "${local.name_prefix}-web"
  network_mode             = "awsvpc"
  requires_compatibilities = ["FARGATE"]
  cpu                      = var.web_cpu
  memory                   = var.web_memory
  execution_role_arn       = aws_iam_role.web_task_execution.arn

  runtime_platform {
    cpu_architecture        = "ARM64"
    operating_system_family = "LINUX"
  }

  container_definitions = jsonencode([
    {
      name      = "web"
      image     = "${data.aws_ecr_repository.web.repository_url}:${var.web_image_tag}"
      essential = true

      portMappings = [
        {
          containerPort = 3000
          protocol      = "tcp"
        }
      ]

      healthCheck = {
        command     = ["CMD-SHELL", "node apps/web/healthcheck.js"]
        interval    = 30
        timeout     = 5
        retries     = 3
        startPeriod = 60
      }

      environment = [
        { name = "NODE_ENV", value = "production" },
        { name = "PORT", value = "3000" },
        # Docker sets HOSTNAME to the container's kernel hostname (the
        # task's ENI private DNS on Fargate), which the image's
        # `ENV HOSTNAME` cannot override. Next.js standalone reads
        # HOSTNAME to choose the listen interface, so this must be set
        # here or the server binds only to eth0 and the loopback health
        # probe fails.
        { name = "HOSTNAME", value = "0.0.0.0" },
        { name = "NEXT_TELEMETRY_DISABLED", value = "1" },
        # apps/web is environment-agnostic; env-specific URL injected
        # here per the apps_web_not_env_specific memory.
        { name = "API_BASE_URL", value = "https://${var.api_subdomain}.${var.root_domain_name}/${var.api_base_path}" },
      ]

      logConfiguration = {
        logDriver = "awslogs"
        options = {
          awslogs-group         = aws_cloudwatch_log_group.web.name
          awslogs-region        = var.aws_region
          awslogs-stream-prefix = "web"
        }
      }
    }
  ])

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web"
  })
}

# Web service. Tasks live in private subnets; the ALB in public subnets
# forwards via the target group. Circuit breaker auto-rolls back if a
# new revision fails to reach steady state (default deploys would just
# stall otherwise). depends_on the listener so the target group is
# attached before the service tries to register targets.
resource "aws_ecs_service" "web" {
  name             = "${local.name_prefix}-web"
  cluster          = aws_ecs_cluster.main.id
  task_definition  = aws_ecs_task_definition.web.arn
  desired_count    = var.web_desired_count
  launch_type      = "FARGATE"
  platform_version = "LATEST"

  health_check_grace_period_seconds = 60

  network_configuration {
    subnets          = aws_subnet.private[*].id
    security_groups  = [aws_security_group.web_tasks.id]
    assign_public_ip = false
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.web.arn
    container_name   = "web"
    container_port   = 3000
  }

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  deployment_minimum_healthy_percent = 100
  deployment_maximum_percent         = 200

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web"
  })

  depends_on = [aws_lb_listener.web_https]
}
