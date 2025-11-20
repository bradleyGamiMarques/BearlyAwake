variable "project_name" {
  description = "Project name, e.g. BearlyAwake"
  type        = string
  default     = "BearlyAwake"
}

variable "aws_region" {
  description = "AWS region to deploy into"
  type        = string
  default     = "us-east-1"
}

variable "root_domain_name" {
  description = "Root domain, e.g. bearlyawake.io"
  type        = string
  default     = "bearlyawake.io"
}

variable "acm_certificate_arn" {
  description = "ACM certificate ARN (must be in us-east-1 for CloudFront)"
  type        = string
}

variable "ephemeral_id" {
  description = "Unique identifier for ephemeral env, e.g. pr-123"
  type        = string
}

