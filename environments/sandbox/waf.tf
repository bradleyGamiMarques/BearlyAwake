# Regional Web ACL attached to the auth API Gateway stage. Default action
# is allow — the rules below explicitly deny abusive traffic.
#
# Two distinct WAF observability features, easily conflated:
#   - visibility_config (the blocks below, per rule + on the ACL): emits
#     CloudWatch metrics (Allowed/Blocked/Counted counters per rule) and
#     surfaces a small sampled subset of matching requests in the WAF
#     Console. ENABLED — cheap and useful for "is this rule firing?"
#   - aws_wafv2_web_acl_logging_configuration (a separate resource, NOT
#     defined here): captures full request details (headers, query params,
#     IP, matched rule, action) to CloudWatch Logs / S3 / Kinesis. OFF —
#     volume scales with request count and can get expensive. Add later
#     if we need a forensic trail or want to debug false positives.
#
# Cost note: WAF v2 bills per web ACL per month + per managed rule group
# per month + per request inspected. For sandbox traffic this is a few
# dollars, but the cost scales with request volume — keep an eye on it
# if traffic grows.
resource "aws_wafv2_web_acl" "auth" {
  name        = "${local.name_prefix}-auth"
  description = "Edge protections for the BearlyAwake auth API: managed rule groups + per-IP rate limit."
  scope       = "REGIONAL"

  default_action {
    allow {}
  }

  # AWS Managed Rules: Common Rule Set. Covers OWASP-style threats (XSS,
  # SQL injection patterns, common request anomalies). override_action=none
  # means we honor the managed rules' own block/count actions. If false
  # positives become a problem, switch to count{} to log without blocking
  # while we tune.
  rule {
    name     = "AWSManagedRulesCommonRuleSet"
    priority = 10

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        vendor_name = "AWS"
        name        = "AWSManagedRulesCommonRuleSet"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.name_prefix}-common"
      sampled_requests_enabled   = true
    }
  }

  # AWS Managed Rules: Known Bad Inputs. Blocks known-malicious request
  # patterns (Log4Shell-style payloads, exploit fingerprints, etc.).
  rule {
    name     = "AWSManagedRulesKnownBadInputsRuleSet"
    priority = 20

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        vendor_name = "AWS"
        name        = "AWSManagedRulesKnownBadInputsRuleSet"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.name_prefix}-known-bad-inputs"
      sampled_requests_enabled   = true
    }
  }

  # AWS Managed Rules: Amazon IP Reputation. Blocks requests from IPs
  # AWS classifies as bots, scrapers, and known-bad sources.
  rule {
    name     = "AWSManagedRulesAmazonIpReputationList"
    priority = 30

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        vendor_name = "AWS"
        name        = "AWSManagedRulesAmazonIpReputationList"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.name_prefix}-ip-reputation"
      sampled_requests_enabled   = true
    }
  }

  # Per-IP rate limit. 2000 requests per 5-minute rolling window, then BLOCK.
  # Tuned for the auth API workload: a real user might burst a handful of
  # requests during sign-up + confirm + sign-in, so 2000 is loose enough to
  # never affect humans but tight enough to choke credential-stuffing /
  # enumeration runs. Priority 100 leaves room to insert more managed rules
  # before the rate limit if needed.
  rule {
    name     = "RateLimitPerIP"
    priority = 100

    action {
      block {}
    }

    statement {
      rate_based_statement {
        limit              = 2000
        aggregate_key_type = "IP"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.name_prefix}-rate-limit"
      sampled_requests_enabled   = true
    }
  }

  visibility_config {
    cloudwatch_metrics_enabled = true
    metric_name                = "${local.name_prefix}-auth"
    sampled_requests_enabled   = true
  }

  tags = local.common_tags
}

resource "aws_wafv2_web_acl_association" "auth" {
  resource_arn = aws_api_gateway_stage.auth.arn
  web_acl_arn  = aws_wafv2_web_acl.auth.arn
}
