output "db_endpoint" {
  value       = aws_db_instance.this.address
  description = "RDS endpoint hostname"
}

output "db_port" {
  value       = aws_db_instance.this.port
  description = "RDS port"
}

output "db_name" {
  value       = aws_db_instance.this.db_name
  description = "DB name"
}

output "db_security_group_id" {
  value       = aws_security_group.db.id
  description = "Security group ID for DB"
}

output "db_subnet_group_name" {
  value       = aws_db_subnet_group.this.name
  description = "DB subnet group name"
}
