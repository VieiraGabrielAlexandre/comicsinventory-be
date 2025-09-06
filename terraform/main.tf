terraform {
  required_version = ">= 1.6.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.50"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
  # backend "s3" {
  #   bucket = "meu-estado-terraform"
  #   key    = "comicsinventory/dev/terraform.tfstate"
  #   region = "sa-east-1"
  # }
}

provider "aws" {
  region = var.region
}

resource "random_id" "suffix" {
  byte_length = 3
}

# Carrega o zip local como filebase64sha256 para versionamento
data "local_file" "package" {
  filename = var.package_path
}
