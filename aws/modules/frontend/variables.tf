variable "project" {
  type = string
}

variable "env" {
  type = string
}

variable "api_origin_domain_name" {
  type        = string
  description = "ALB DNS name used as API origin for CloudFront"
}

variable "acm_certificate_arn" {
  type        = string
  description = "ACM certificate ARN for CloudFront custom domain (us-east-1)"
  default     = ""
}

variable "domain_name" {
  type        = string
  description = "Custom domain name for CloudFront (e.g. auth.example.com)"
  default     = ""
}
