variable "acm_certificate_arn" {
  description = "ACM certificate ARN (must be in us-east-1 for CloudFront)"
  type        = string
}

variable "api_cloudfront_function_arn" {
  description = "Optional CloudFront ARN to associate with /api viewer requests"
  type        = string
  default     = ""
}

variable "api_enabled" {
  description = "Whether to route /api/* through this distribution to an API Gateway origin"
  type        = bool
  default     = false
}

variable "api_execute_domain_name" {
  description = <<DESC
API Gateway execute-api domain name (no protocol), e.g.
  abcd1234.execute-api.us-west-1.amazonaws.com
  api_execute_domain_name -> required when api_enabled == true
DESC
  type        = string
  default     = ""
  validation {
    condition     = var.api_enabled == false || length(trimspace(var.api_execute_domain_name)) > 0
    error_message = "When api_enabled is true, api_execute_domain_name must be set to a non-empty execute-api domain name, e.g. abcd1234.execute-api.us-west-1.amazonaws.com"
  }
}
variable "api_path_pattern" {
  description = "Path pattern for routing API requests to API Gateway through CloudFront."
  type        = string
  default     = "api/*"
}

variable "api_stage_name" {
  description = "Stage name of the API Gateway REST API (e.g. api). Used as the origin_path"
  type        = string
  default     = "api"
}

variable "bucket_arn" {
  description = "ARN of the S3 bucket backing the static site"
  type        = string
}

variable "bucket_name" {
  description = "Name of the S3 bucket backing the static site"
  type        = string
}

variable "bucket_regional_domain_name" {
  description = "Regional domain name of the S3 bucket (for CloudFront origin)"
  type        = string
}

variable "create_origin_access_control" {
  description = "Whether this module should create a CloudFront Origin Access Control"
  type        = bool
  default     = true
}

variable "environment" {
  description = "Environment name, e.g. dev, prod, pr-123"
  type        = string
}

variable "price_class" {
  description = "CloudFront price class"
  type        = string
  default     = "PriceClass_100"
}

variable "origin_access_control_id" {
  description = "ID of an existing CloudFront Origin Access Control to reuse when create_origin_access_control is false"
  type        = string
  default     = ""
  validation {
    condition     = var.create_origin_access_control || length(trimspace(var.origin_access_control_id)) > 0
    error_message = "origin_access_control_id must be set when create_origin_access_control is false"
  }
}

variable "project_name" {
  description = "Project name, e.g. BearlyAwake"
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

