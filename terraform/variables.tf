variable "project" {
  type    = string
  default = "comicsinventory"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "region" {
  type    = string
  default = "sa-east-1"
}

# Caminho local do zip gerado pelo Makefile (dist/function.zip)
variable "package_path" {
  type    = string
  default = "../dist/function.zip"
}

# Env vars obrigatórias
variable "api_key" {
  type = string
}

variable "jwt_secret" {
  type = string
}

variable "jwt_issuer" {
  type    = string
  default = "comicsinventory-api"
}

variable "jwt_ttl" {
  type    = number
  default = 1800
}

# DB (externo)
variable "db_host" {
  type = string
}

variable "db_port" {
  type    = string
  default = "3306"
}

variable "db_user" {
  type = string
}

variable "db_pass" {
  type = string
}

variable "db_name" {
  type = string
}

variable "db_tls" {
  type    = string
  default = "required" # required | skip-verify | custom-ca | false
}
