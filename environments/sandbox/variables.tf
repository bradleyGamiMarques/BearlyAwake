variable "aws_region" {
  description = "AWS region to deploy into"
  type        = string
  default     = "us-east-1"
}

variable "project_name" {
  description = "Project name for tagging."
  type        = string
  default     = "BearlyAwake"
}

variable "environment_name" {
  description = "Environment name used in resource names and tags."
  type        = string
  default     = "sandbox"
}

variable "root_domain_name" {
  description = "Root domain hosted in Route 53."
  type        = string
  default     = "bearlyawake.io"
}
