# Lookup hosted zone for bearlyawake.io in the root account
data "aws_route53_zone" "primary" {
  name         = var.root_domain_name
  private_zone = false
}
