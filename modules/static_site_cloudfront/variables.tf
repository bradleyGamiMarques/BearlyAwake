// File: modules/static_site_cloudfront/variables.tf

variable "project_name" {
  description = "Project name, e.g. BearlyAwake"
  type        = string
}

variable "environment" {
  description = "Environment name, e.g. dev, prod, ephemeral-pr-123"
  type        = string
}

variable "root_domain_name" {
  description = "Root domain, e.g. bearlyawake.io"
  type        = string
}

variable "subdomain" {
  description = "Subdomain for this site, e.g. dev, prod, pr-123"
  type        = string
}

variable "bucket_name" {
  description = "Name of the S3 bucket backing the static site"
  type        = string
}

variable "bucket_arn" {
  description = "ARN of the S3 bucket backing the static site"
  type        = string
}

variable "bucket_regional_domain_name" {
  description = "Regional domain name of the S3 bucket (for CloudFront origin)"
  type        = string
}

variable "acm_certificate_arn" {
  description = "ACM certificate ARN (must be in us-east-1 for CloudFront)"
  type        = string
}

variable "price_class" {
  description = "CloudFront price class"
  type        = string
  default     = "PriceClass_100"
}

