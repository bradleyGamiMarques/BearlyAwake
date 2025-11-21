output "preview_url" {
  description = "HTTPS URL for this ephemeral environment"
  value       = "https://${local.fqdn}"
}
