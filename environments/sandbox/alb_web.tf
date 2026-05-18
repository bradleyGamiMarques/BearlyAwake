# Internet-facing ALB sitting in the public subnets across both AZs.
# Access is gated by the alb_web security group — only CloudFront
# origin-facing IPs can reach it on 443. No HTTP listener needed since
# CloudFront speaks HTTPS to origin and direct browser access is
# blocked at the SG anyway.
resource "aws_lb" "web" {
  name                       = "${local.name_prefix}-web-alb"
  internal                   = false
  load_balancer_type         = "application"
  security_groups            = [aws_security_group.alb_web.id]
  subnets                    = aws_subnet.public[*].id
  enable_http2               = true
  enable_deletion_protection = false

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web-alb"
  })
}

# Target group: Fargate tasks register their IPs (target_type = ip).
# Health check hits /api/health on every container; tasks fail out of
# rotation within ~20s (2 failed checks × 10s interval). Deregistration
# delay shortened from the 300s default so rolling deploys cycle quickly
# in sandbox.
resource "aws_lb_target_group" "web" {
  name                 = "${local.name_prefix}-web-tg"
  port                 = 3000
  protocol             = "HTTP"
  vpc_id               = aws_vpc.main.id
  target_type          = "ip"
  deregistration_delay = 30

  health_check {
    path                = "/api/health"
    matcher             = "200"
    interval            = 10
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 2
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web-tg"
  })
}

# HTTPS listener: wildcard cert from environments/global covers
# sandbox.bearlyawake.io (the public name CloudFront serves). The cert
# does NOT match the ALB's auto-generated DNS, but CloudFront
# (origin_protocol_policy = "https-only") validates only cert trust,
# not CN — so the mismatch is harmless on the origin connection.
resource "aws_lb_listener" "web_https" {
  load_balancer_arn = aws_lb.web.arn
  port              = 443
  protocol          = "HTTPS"
  ssl_policy        = "ELBSecurityPolicy-TLS13-1-2-2021-06"
  certificate_arn   = data.terraform_remote_state.global.outputs.site_cert_arn

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.web.arn
  }

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web-https"
  })
}
