locals {
  project     = var.project
  env         = var.environment
  region      = var.region
  bucket_name = "${var.project}-${var.environment}-${var.region}-artifacts-${random_id.suffix.hex}"
  lambda_name = "${var.project}-${var.environment}-api"
}