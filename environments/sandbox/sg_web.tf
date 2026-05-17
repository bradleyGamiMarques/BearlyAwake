# CloudFront origin-facing IPs as a managed prefix list. Restricts
# direct ALB access to traffic that originated at a CloudFront edge.
# Note: this prefix list covers ANY CloudFront distribution globally —
# tighter scoping would require a custom origin header secret. For
# sandbox the prefix list is sufficient; revisit for prod.
data "aws_ec2_managed_prefix_list" "cloudfront" {
  name = "com.amazonaws.global.cloudfront.origin-facing"
}

# ALB security group: only CloudFront edge IPs can hit 443. No direct
# internet access. Egress open so the ALB can forward to tasks.
resource "aws_security_group" "alb_web" {
  name        = "${local.name_prefix}-alb-web"
  description = "Web ALB; ingress restricted to CloudFront origin-facing IPs"
  vpc_id      = aws_vpc.main.id

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-alb-web"
  })
}

resource "aws_vpc_security_group_ingress_rule" "alb_web_https_from_cloudfront" {
  security_group_id = aws_security_group.alb_web.id
  description       = "HTTPS from CloudFront origin-facing prefix list"
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
  prefix_list_id    = data.aws_ec2_managed_prefix_list.cloudfront.id
}

resource "aws_vpc_security_group_egress_rule" "alb_web_all" {
  security_group_id = aws_security_group.alb_web.id
  description       = "Allow ALB to forward to task targets"
  ip_protocol       = "-1"
  cidr_ipv4         = "0.0.0.0/0"
}

# Web tasks security group: only the ALB SG can reach the container
# port. Egress open so tasks can pull from ECR, fetch secrets, call
# Cognito via the API, etc.
resource "aws_security_group" "web_tasks" {
  name        = "${local.name_prefix}-web-tasks"
  description = "Web Fargate tasks; ingress only from the ALB SG"
  vpc_id      = aws_vpc.main.id

  tags = merge(local.common_tags, {
    Name = "${local.name_prefix}-web-tasks"
  })
}

resource "aws_vpc_security_group_ingress_rule" "web_tasks_from_alb" {
  security_group_id            = aws_security_group.web_tasks.id
  description                  = "Container port from the ALB SG only"
  ip_protocol                  = "tcp"
  from_port                    = 3000
  to_port                      = 3000
  referenced_security_group_id = aws_security_group.alb_web.id
}

resource "aws_vpc_security_group_egress_rule" "web_tasks_all" {
  security_group_id = aws_security_group.web_tasks.id
  description       = "Tasks need outbound for ECR, Secrets Manager, Cognito API, etc."
  ip_protocol       = "-1"
  cidr_ipv4         = "0.0.0.0/0"
}
