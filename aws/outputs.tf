output "vpc_id" {
  value       = module.network.vpc_id
  description = "VPC ID"
}

output "public_subnet_ids" {
  value       = module.network.public_subnet_ids
  description = "Public subnet IDs"
}

output "private_subnet_ids" {
  value       = module.network.private_subnet_ids
  description = "Private subnet IDs"
}

output "alb_dns_name" {
  value       = module.backend.alb_dns_name
  description = "Public DNS name of the ALB (API origin for CloudFront)"
}

output "cloudfront_domain_name" {
  value       = module.frontend.cloudfront_domain_name
  description = "CloudFront distribution domain name"
}

output "frontend_bucket_name" {
  value       = module.frontend.bucket_name
  description = "S3 bucket name for frontend static files"
}

output "ecr_repository_url" {
  value       = module.backend.ecr_repository_url
  description = "ECR repository URL for backend image"
}

output "ecs_cluster_name" {
  value       = module.backend.ecs_cluster_name
  description = "ECS cluster name for backend"
}

output "ecs_service_name" {
  value       = module.backend.ecs_service_name
  description = "ECS service name for backend"
}

output "db_endpoint" {
  value       = module.db.db_endpoint
  description = "RDS MySQL endpoint for backend"
}

output "db_port" {
  value       = module.db.db_port
  description = "RDS MySQL port"
}

output "db_name" {
  value       = module.db.db_name
  description = "Database name"
}

output "db_security_group_id" {
  value       = module.db.db_security_group_id
  description = "Security group ID attached to the DB instance"
}

output "db_subnet_group_name" {
  value       = module.db.db_subnet_group_name
  description = "DB subnet group name"
}
