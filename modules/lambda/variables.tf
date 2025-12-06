variable "function_name" {
  description = "Unique name for your Lambda Function (required)"
  type        = string
}

variable "lambda_execution_role_arn" {
  description = "ARN of the function's execution role (required)"
  type        = string
}

variable "architectures" {
  description = "Instruction set architecture for your Lambda function. Valid values are [\"x86_64\"] and [\"arm64\"] (optional)"
  type        = list(string)
  default     = ["x86_64"]
}

variable "dead_letter_config" {
  description = "Configuration block for dead letter queue (optional)"
  type = object({
    target_arn = string
  })
  default = null
}

variable "description" {
  description = "Description of what your Lambda function does (optional)"
  type        = string
  default     = null
}

variable "environment" {
  description = "Configuration block for environment variables (optional)"
  type = object({
    variables = map(string)
  })
  default = null
}

variable "filename" {
  description = "Path to the local deployment package zip file for the Lambda function"
  type        = string
}

variable "handler" {
  description = "Function entry point in your code. Required when package_type is Zip."
  type        = string
  default     = null

  validation {
    condition = var.package_type != "Zip" || (
      var.handler != null && trimspace(var.handler) != ""
    )
    error_message = "A non-empty handler is required when package_type is Zip."
  }
}

variable "layers" {
  description = "List of Lambda Layer Version ARNs (maximum of 5) to attach to your Lambda Function (optional)"
  type        = list(string)
  default     = null

  validation {
    condition     = var.layers == null || length(var.layers) <= 5
    error_message = "A maximum of five Lambda Layer Version ARNs is permitted per Lambda function."
  }
}

variable "memory_size" {
  description = "Amount of memory in MB your Lambda Function can use at runtime. Valid value between 128 MB to 10,240 MB (10 GB), in 1 MB increments. Defaults to 128 (optional)"
  type        = number
  default     = 128
}

variable "package_type" {
  description = "Lambda deployment package type. Valid values are Zip and Image. Defaults to Zip (optional)"
  type        = string
  default     = "Zip"
}

variable "publish" {
  description = "Whether to publish a new Lambda function version on each update (optional)"
  type        = bool
  default     = false
}

variable "region" {
  description = "Region where this resource will be managed"
  type        = string
  default     = "us-east-1"
}

variable "runtime" {
  description = "Identifier of the function's runtime. Required if package_type is Zip (optional)"
  type        = string
  default     = "provided.al2023"
}

variable "source_code_hash" {
  description = "Base64-encoded SHA256 hash of the package file. Used to trigger updates when the source code changes (optional)"
  type        = string
  default     = null
}

variable "tags" {
  description = "Tags to apply to created resources"
  type        = map(string)
  default     = {}
}

variable "timeout" {
  description = "Amount of time your Lambda function has to run in seconds. Defaults to 3. Valid values are between 1 and 900 (optional)"
  type        = number
  default     = 3

  validation {
    condition     = var.timeout >= 1 && var.timeout <= 900
    error_message = "Invalid value for variable timeout. Valid values are between 1 and 900 seconds."
  }
}
