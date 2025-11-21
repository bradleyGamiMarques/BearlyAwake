variable "project_name" {
  description = "Name of this project / stack ( used in tags & resource names)."
  type        = string
  default     = "BearlyAwake"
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
