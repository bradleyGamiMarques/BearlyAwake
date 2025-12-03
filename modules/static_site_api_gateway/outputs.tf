output "execute_api_domain_name" {
  description = "Execute-API domain name for this REST API (without stage), e.g. abcd1234.execute-api.us-west-1.amazonaws.com"
  value       = "${aws_api_gateway_rest_api.this.id}.execute-api.${data.aws_region.current.region}.amazonaws.com"
}

output "invoke_url" {
  description = "Base invoke URL for this API stage (execute-api domain + stage path, no trailing slash)"
  value       = "https://${aws_api_gateway_rest_api.this.id}.execute-api.${data.aws_region.current.region}.amazonaws.com/${aws_api_gateway_stage.this.stage_name}"
}

output "rest_api_id" {
  description = "ID of the API Gateway REST API"
  value       = aws_api_gateway_rest_api.this.id
}

output "stage_name" {
  description = "Deployed stage name for this API (e.g. api)"
  value       = aws_api_gateway_stage.this.stage_name
}

