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

variable "app_name" {
  description = "App name for use in resource names."
  type        = string
  default     = "bearlyawake"
}

variable "environment_name" {
  description = "Environment name used in resource names, tags, and the API Gateway stage name."
  type        = string
  default     = "sandbox"
}

variable "root_domain_name" {
  description = "Root domain hosted in Route 53."
  type        = string
  default     = "bearlyawake.io"
}

variable "api_subdomain" {
  description = "Subdomain for the auth API custom domain (combined with root_domain_name)."
  type        = string
  default     = "api"
}

variable "api_base_path" {
  description = "Base path mapping for the API custom domain. The full URL becomes https://<api_subdomain>.<root_domain_name>/<api_base_path>/auth/*."
  type        = string
  default     = "v1"
}
