data "aws_iam_policy_document" "this" {
  dynamic "statement" {
    for_each = var.statements

    content {
      effect  = statement.value.effect
      actions = statement.value.actions

      # Optional resources – fine to be null for trust policies
      resources = try(statement.value.resources, null)

      # Optional principals – must never be null for for_each
      dynamic "principals" {
        for_each = statement.value.principals != null ? statement.value.principals : []

        content {
          type        = principals.value.type
          identifiers = principals.value.identifiers
        }
      }

      # Optional conditions –  also must not be null for for_each
      dynamic "condition" {
        for_each = statement.value.conditions != null ? statement.value.conditions : []

        content {
          test     = condition.value.test
          variable = condition.value.variable
          values   = condition.value.values
        }
      }
    }
  }
}

