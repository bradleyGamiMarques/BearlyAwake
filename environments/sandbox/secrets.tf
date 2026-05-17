// Cognito app-client secret, stored so the auth Lambdas can fetch it
// at cold-start to derive SECRET_HASH on every credentialed Cognito
// call (and to authenticate RevokeToken). The browser never sees this
// value — keeping it server-side is the whole point of using a
// confidential app client.
//
// Why Secrets Manager and not SSM Parameter Store SecureString: we
// committed to Secrets Manager when the per-route Lambdas needed a
// store for the Cognito app-client secret, and ~$0.40/month for one
// secret is acceptable. Native rotation hooks stay an option if we
// ever want them. SSM SecureString would also work and is fee-free;
// consider a swap if the secrets footprint grows.
//
// The value is sourced directly from the app client's client_secret
// attribute, so any future regenerate_secret rotation flows through
// transparently. No hand-copying.
resource "aws_secretsmanager_secret" "cognito_client" {
  name        = "${local.name_prefix}-cognito-client-secret"
  description = "Cognito user pool app-client secret used by the auth Lambdas to derive SECRET_HASH."
  tags        = local.common_tags
}

resource "aws_secretsmanager_secret_version" "cognito_client" {
  secret_id     = aws_secretsmanager_secret.cognito_client.id
  secret_string = aws_cognito_user_pool_client.web.client_secret
}
