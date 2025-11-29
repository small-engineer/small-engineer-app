output "alb_dns_name" {
  value = aws_lb.api.dns_name
}

output "alb_arn" {
  value = aws_lb.api.arn
}

output "alb_target_group_arn" {
  value = aws_lb_target_group.api.arn
}

output "ecs_cluster_name" {
  value = aws_ecs_cluster.api.name
}

output "ecs_service_name" {
  value = aws_ecs_service.api.name
}

output "ecr_repository_url" {
  value = aws_ecr_repository.api.repository_url
}

output "db_host" {
  value       = var.db_host
  description = "Database host used by backend (passed as DB_HOST env)"
}
