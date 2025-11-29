variable "project" {
  type        = string
  description = "Project name (e.g. small-engineer)"
  default     = "small-engineer"
}

variable "env" {
  type        = string
  description = "Environment name (e.g. dev, stg, prod)"
  default     = "dev"
}

variable "region" {
  type        = string
  description = "AWS region"
  default     = "ap-northeast-1"
}

variable "vpc_cidr" {
  type        = string
  description = "VPC CIDR block"
  default     = "10.20.0.0/16"
}

variable "backend_image_tag" {
  type        = string
  description = "Tag for backend container image in ECR"
  default     = "latest"
}

variable "db_port" {
  type        = string
  description = "Database port for backend"
  default     = "3306"
}

variable "db_user" {
  type        = string
  description = "Database user for backend"
}

variable "db_password" {
  type        = string
  description = "Database password for backend"
  sensitive   = true
}

variable "db_name" {
  type        = string
  description = "Database name for backend"
  default     = "web"
}

variable "jwt_secret" {
  type        = string
  description = "JWT secret used by backend"
  sensitive   = true
}

variable "verify_base_url" {
  type        = string
  description = "Base URL used in signup verification mail (e.g. https://auth.example.com/signup/complete)"
}

variable "acm_certificate_arn" {
  type        = string
  description = "ACM certificate ARN in us-east-1 for CloudFront custom domain (managed outside this module)"
  default     = ""
}

variable "domain_name" {
  type        = string
  description = "Custom domain name for CloudFront (e.g. auth.example.com). Leave empty to use default CF domain."
  default     = ""
}

variable "ses_smtp_host" {
  type        = string
  description = "SES SMTP host (e.g. email-smtp.ap-northeast-1.amazonaws.com)"
}

variable "ses_smtp_port" {
  type        = string
  description = "SES SMTP port (e.g. 587)"
  default     = "587"
}

variable "iam_user" {
  type        = string
  description = "IAM user name associated with SES SMTP credentials"
}

variable "ses_smtp_user" {
  type        = string
  description = "SES SMTP username"
}

variable "ses_smtp_pass" {
  type        = string
  description = "SES SMTP password"
  sensitive   = true
}

variable "ses_from" {
  type        = string
  description = "From address used for SES emails (e.g. noreply@mail.example.com)"
}
