variable "project" {
  type = string
}

variable "env" {
  type = string
}

variable "vpc_id" {
  type = string
}

variable "public_subnet_ids" {
  type = list(string)
}

variable "private_subnet_ids" {
  type = list(string)
}

variable "container_image_tag" {
  type = string
}

variable "db_host" {
  type = string
}

variable "db_port" {
  type = string
}

variable "db_user" {
  type = string
}

variable "db_password" {
  type      = string
  sensitive = true
}

variable "db_name" {
  type = string
}

variable "jwt_secret" {
  type      = string
  sensitive = true
}

variable "verify_base_url" {
  type = string
}

variable "ses_smtp_host" {
  type = string
}

variable "ses_smtp_port" {
  type = string
}

variable "iam_user" {
  type = string
}

variable "ses_smtp_user" {
  type = string
}

variable "ses_smtp_pass" {
  type      = string
  sensitive = true
}

variable "ses_from" {
  type = string
}
