resource "aws_ses_domain_identity" "bearlyawake" {
  domain = var.root_domain_name
}

resource "aws_ses_domain_dkim" "bearlyawake" {
  domain = aws_ses_domain_identity.bearlyawake.domain
}

# TXT record proving we control the domain. SES looks for this at
# _amazonses.<domain> when transitioning the identity to VERIFIED.
resource "aws_route53_record" "ses_verification" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = "_amazonses.${var.root_domain_name}"
  type    = "TXT"
  ttl     = 600
  records = [aws_ses_domain_identity.bearlyawake.verification_token]
}

# DKIM CNAMEs — 3 records, one per token. Allows SES to sign outbound mail
# so receiving servers can verify it really came from us.
resource "aws_route53_record" "ses_dkim" {
  count   = 3
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = "${aws_ses_domain_dkim.bearlyawake.dkim_tokens[count.index]}._domainkey.${var.root_domain_name}"
  type    = "CNAME"
  ttl     = 600
  records = ["${aws_ses_domain_dkim.bearlyawake.dkim_tokens[count.index]}.dkim.amazonses.com"]
}

# SPF: declares SES as the only authorized sender for this domain.
# If we add Google Workspace or another provider later, merge their
# include: directives into the same record (only one SPF TXT allowed per name).
resource "aws_route53_record" "ses_spf" {
  zone_id = data.aws_route53_zone.primary.zone_id
  name    = var.root_domain_name
  type    = "TXT"
  ttl     = 600
  records = ["v=spf1 include:amazonses.com -all"]
}

# Lets the Cognito service principal call ses:SendEmail / ses:SendRawEmail
# from this identity. Scoped by SourceAccount so only user pools in our
# account can use it (no cross-account abuse if the ARN ever leaks).
module "ses_cognito_send_policy_document" {
  source = "../../modules/iam_policy_document"

  statements = [
    {
      effect  = "Allow"
      actions = ["ses:SendEmail", "ses:SendRawEmail"]
      resources = [
        aws_ses_domain_identity.bearlyawake.arn,
      ]
      principals = [
        {
          type        = "Service"
          identifiers = ["cognito-idp.amazonaws.com"]
        }
      ]
      conditions = [
        {
          test     = "StringEquals"
          variable = "aws:SourceAccount"
          values   = [data.aws_caller_identity.current.account_id]
        }
      ]
    }
  ]
}

resource "aws_ses_identity_policy" "cognito_send" {
  identity = aws_ses_domain_identity.bearlyawake.arn
  name     = "${var.project_name}-cognito-send"
  policy   = module.ses_cognito_send_policy_document.json
}
