variable "aws_region" {
  description = "AWS region to deploy into"
  type        = string
  default     = "us-east-1"
}

variable "project_name" {
  description = "Project name for tagging global resources."
  type        = string
  default     = "BearlyAwake"
}

variable "root_domain_name" {
  description = "Root domain hosted in Route 53."
  type        = string
  default     = "bearlyawake.io"
}

variable "dev_environment" {
  description = "Environment label for dev"
  type        = string
  default     = "dev"
}

