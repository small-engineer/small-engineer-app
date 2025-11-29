terraform {
  required_version = ">= 1.6.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

module "network" {
  source = "./modules/network"

  project = var.project
  env     = var.env

  vpc_cidr = var.vpc_cidr
}

module "db" {
  source = "./modules/db"

  project = var.project
  env     = var.env

  vpc_id             = module.network.vpc_id
  vpc_cidr           = var.vpc_cidr
  private_subnet_ids = module.network.private_subnet_ids

  db_name     = var.db_name
  db_user     = var.db_user
  db_password = var.db_password
  db_port     = var.db_port
}

module "backend" {
  source = "./modules/backend"

  project = var.project
  env     = var.env

  vpc_id             = module.network.vpc_id
  private_subnet_ids = module.network.private_subnet_ids
  public_subnet_ids  = module.network.public_subnet_ids

  container_image_tag = var.backend_image_tag

  db_host     = module.db.db_endpoint
  db_port     = var.db_port
  db_user     = var.db_user
  db_password = var.db_password
  db_name     = var.db_name

  jwt_secret      = var.jwt_secret
  verify_base_url = var.verify_base_url

  ses_smtp_host = var.ses_smtp_host
  ses_smtp_port = var.ses_smtp_port
  iam_user      = var.iam_user
  ses_smtp_user = var.ses_smtp_user
  ses_smtp_pass = var.ses_smtp_pass
  ses_from      = var.ses_from
}

module "frontend" {
  source = "./modules/frontend"

  project = var.project
  env     = var.env

  api_origin_domain_name = module.backend.alb_dns_name

  acm_certificate_arn = var.acm_certificate_arn
  domain_name         = var.domain_name
}
