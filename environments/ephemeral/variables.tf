variable "aws_region" {
  description = "AWS region to deploy into"
  type        = string
  default     = "us-east-1"
}

variable "ephemeral_id" {
  description = "Unique identifier for ephemeral env, e.g. pr-123"
  type        = string

}

variable "project_name" {
  description = "Project name, e.g. BearlyAwake"
  type        = string
  default     = "BearlyAwake"
}

variable "root_domain_name" {
  description = "Root domain hosted in Route 53."
  type        = string
  default     = "bearlyawake.io"
}
