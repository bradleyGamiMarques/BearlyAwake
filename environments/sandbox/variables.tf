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
  description = "Subdomain for the auth API custom domain (combined with root_domain_name). Sandbox uses 'sandbox.api' so 'api' stays free for prod."
  type        = string
  default     = "sandbox.api"
}

variable "api_base_path" {
  description = "Base path mapping for the API custom domain. The full URL becomes https://<api_subdomain>.<root_domain_name>/<api_base_path>/auth/*."
  type        = string
  default     = "v1"
}

variable "web_subdomain" {
  description = "Subdomain for the web app (combined with root_domain_name). Sandbox uses 'sandbox'; prod would override to '' (apex)."
  type        = string
  default     = "sandbox"
}

variable "web_image_tag" {
  description = "ECR image tag for the web container. Required — usually set by 'make sandbox-apply' to the current git short SHA. Empty default exists only to surface a clearer validation error than 'required variable missing'."
  type        = string
  default     = ""

  validation {
    condition     = length(var.web_image_tag) > 0
    error_message = "web_image_tag must be set (e.g., the current git short SHA). Run via 'make sandbox-apply' to set automatically, or pass -var web_image_tag=<sha>."
  }
}

variable "web_desired_count" {
  description = "Number of web Fargate tasks. Set to 0 to scale down at end of day without destroying anything else."
  type        = number
  default     = 2
}

variable "web_cpu" {
  description = "Fargate CPU units for the web task. 512 = 0.5 vCPU."
  type        = number
  default     = 512
}

variable "web_memory" {
  description = "Fargate memory (MiB) for the web task. Must pair validly with web_cpu; 1024 with 512 CPU is the smallest sensible Fargate ARM64 combination."
  type        = number
  default     = 1024
}
