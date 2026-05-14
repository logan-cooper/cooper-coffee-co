output "ec2_public_ip" {
  description = "EC2 public IP — add as EC2_IP GitHub variable"
  value       = module.ec2.public_ip
}

output "ecr_backend_url" {
  description = "ECR backend repository URL"
  value       = module.ecr.backend_repo_url
}

output "ecr_frontend_url" {
  description = "ECR frontend repository URL"
  value       = module.ecr.frontend_repo_url
}

output "cloudfront_domain" {
  description = "CloudFront domain for product images — use as CLOUDFRONT_BASE_URL"
  value       = "https://${module.s3_cdn.cloudfront_domain}"
}

output "cognito_user_pool_id" {
  description = "Cognito user pool ID"
  value       = module.cognito.user_pool_id
}

output "cognito_client_id" {
  description = "Cognito app client ID"
  value       = module.cognito.client_id
}

output "cognito_issuer_url" {
  description = "Cognito JWKS issuer URL"
  value       = module.cognito.issuer_url
}

output "deploy_role_arn" {
  description = "GitHub Actions deploy role ARN — add as DEPLOY_ROLE_ARN GitHub secret"
  value       = module.iam_oidc.deploy_role_arn
}

output "db_secret_name" {
  description = "Secrets Manager secret name for DB credentials"
  value       = module.secrets.db_secret_name
}
