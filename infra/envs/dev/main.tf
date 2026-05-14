terraform {
  required_version = ">= 1.6"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    tls = {
      source  = "hashicorp/tls"
      version = "~> 4.0"
    }
  }
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = local.common_tags
  }
}

locals {
  common_tags = {
    Project     = "roastery"
    Environment = var.environment
    ManagedBy   = "terraform"
  }
}

module "vpc" {
  source = "../../modules/vpc"

  project              = var.project
  availability_zones   = var.availability_zones
  tags                 = local.common_tags
}

module "ecr" {
  source  = "../../modules/ecr"
  project = var.project
  tags    = local.common_tags
}

module "rds" {
  source = "../../modules/rds"

  project               = var.project
  vpc_id                = module.vpc.vpc_id
  private_subnet_ids    = module.vpc.private_subnet_ids
  ec2_security_group_id = module.ec2.security_group_id
  db_name               = var.db_name
  db_username           = var.db_username
  db_password           = var.db_password
  tags                  = local.common_tags
}

module "secrets" {
  source = "../../modules/secrets"

  project     = var.project
  environment = var.environment
  db_username = var.db_username
  db_password = var.db_password
  db_endpoint = module.rds.endpoint
  db_name     = var.db_name
  tags        = local.common_tags
}

module "s3_cdn" {
  source = "../../modules/s3-cdn"

  project     = var.project
  environment = var.environment
  tags        = local.common_tags
}

module "cognito" {
  source = "../../modules/cognito"

  project       = var.project
  aws_region    = var.aws_region
  callback_urls = ["https://${module.ec2.public_ip}/api/auth/callback", "http://localhost:3000/api/auth/callback"]
  logout_urls   = ["https://${module.ec2.public_ip}", "http://localhost:3000"]
  tags          = local.common_tags
}

module "ec2" {
  source = "../../modules/ec2"

  project                   = var.project
  vpc_id                    = module.vpc.vpc_id
  public_subnet_id          = module.vpc.public_subnet_ids[0]
  aws_region                = var.aws_region
  ssh_public_key            = var.ssh_public_key
  db_secret_arn             = module.secrets.db_secret_arn
  product_images_bucket_arn = module.s3_cdn.bucket_arn
  ecr_repo_arn              = module.ecr.backend_repo_arn
  tags                      = local.common_tags
}

module "iam_oidc" {
  source = "../../modules/iam-oidc"

  project      = var.project
  github_repo  = var.github_repo
  ecr_repo_arn = module.ecr.backend_repo_arn
  tags         = local.common_tags
}
