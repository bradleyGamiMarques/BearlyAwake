variable "project_name" {
  description = "Name of this project / stack ( used in tags & resource names)."
  type        = string
  default     = "BearlyAwake"
}

variable "domain_name" {
  description = "Hosted zone root domain in Route53."
  type        = string
}

variable "site_domain_name" {
  description = "The exact domain for this app (e.g. dev.bearlyawake.io)."
  type        = string
}

variable "aws_region" {
  description = "AWS region to deploy into"
  type        = string
  default     = "us-east-1"
}

variable "environment" {
  description = "Environment for resources"
  type        = string
  default     = "dev"
}

variable "acm_certificate_arn" {
  description = "ARN of the ACM certificate from the global stack."
  type        = string
}

variable "bucket_name" {
  description = "S3 bucket name for this environment's web app assets."
  type        = string
}

