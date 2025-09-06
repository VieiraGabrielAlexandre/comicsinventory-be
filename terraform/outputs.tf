output "function_name" {
  value = aws_lambda_function.api.function_name
}

output "function_url" {
  value = aws_lambda_function_url.api_url.function_url
}

output "artifacts_bucket" {
  value = aws_s3_bucket.artifacts.bucket
}
