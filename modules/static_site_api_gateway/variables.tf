variable "api_gateway_name" {
  description = "Name of the API Gateway REST API"
  type        = string
}

variable "region" {
  description = "AWS Region to deploy the API Gateway into"
  type        = string
  default     = "us-east-1"
}

variable "tags" {
  description = "Tags to apply to created resources"
  type        = map(string)
  default     = {}
}

