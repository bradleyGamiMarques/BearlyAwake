output "id" {
  description = "Identifier for the policy document."
  value       = data.aws_iam_policy_document.this.id
}

output "json" {
  description = "Rendered IAM policy document as JSON."
  value       = data.aws_iam_policy_document.this.json
}


