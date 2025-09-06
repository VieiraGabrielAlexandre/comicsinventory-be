resource "aws_lambda_function" "api" {
  function_name = local.lambda_name
  description   = "ComicsInventory API (Go) via Function URL"
  role          = aws_iam_role.lambda_role.arn
  architectures = ["x86_64"]
  package_type  = "Zip"
  s3_bucket     = aws_s3_bucket.artifacts.bucket
  s3_key        = aws_s3_object.lambda_zip.key
  handler       = "bootstrap"
  runtime       = "provided.al2023"
  timeout       = 15
  memory_size   = 256
  publish       = true

  environment {
    variables = {
      # API/JWT
      API_KEY    = var.api_key
      JWT_SECRET = var.jwt_secret
      JWT_ISSUER = var.jwt_issuer
      JWT_TTL    = tostring(var.jwt_ttl)

      # DB externo
      DB_HOST = var.db_host
      DB_PORT = var.db_port
      DB_USER = var.db_user
      DB_PASS = var.db_pass
      DB_NAME = var.db_name
      DB_TLS  = var.db_tls

      # PORT não é usada no Lambda, mas deixamos por compat
      PORT = "8080"
    }
  }

  tags = {
    Project = local.project
    Env     = local.env
  }

  depends_on = [
    aws_iam_role_policy_attachment.cw_logs
  ]
}

# Function URL (HTTP público sem autenticação)
resource "aws_lambda_function_url" "api_url" {
  function_name      = aws_lambda_function.api.function_name
  authorization_type = "NONE"
  cors {
    allow_origins = ["*"]
    allow_methods = ["GET", "POST", "PUT", "DELETE", "PATCH"]
    allow_headers = ["*"]
  }
}

# Permission para invocação via URL (pública)
resource "aws_lambda_permission" "allow_url_invoke" {
  statement_id           = "FunctionURLAllowPublicInvoke"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.api.function_name
  principal              = "*"
  function_url_auth_type = "NONE"
}
