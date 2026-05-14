output "deploy_role_arn" {
  description = "ARN of the GitHub Actions deploy role — store as DEPLOY_ROLE_ARN GitHub secret"
  value       = aws_iam_role.github_deploy.arn
}
