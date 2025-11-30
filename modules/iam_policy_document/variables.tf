variable "statements" {
  description = "List of IAM policy statements to include in the policy document."
  type = list(object({
    effect  = string
    actions = list(string)

    # Optional: for permission policies (S3, Logs, etc.)
    # For trust/assume-role policies, you can omit this.
    resources = optional(list(string))

    # Optional: for trust policies (assume role) and others
    principals = optional(list(object({
      type        = string
      identifiers = list(string)
    })))

    # Optional: for fine-grained control
    conditions = optional(list(object({
      test     = string
      variable = string
      values   = list(string)
    })))
  }))
}

