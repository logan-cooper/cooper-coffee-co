variable "project" {
  type = string
}

variable "github_repo" {
  description = "GitHub repo in org/repo format, e.g. logancooper/cooper-coffee-co"
  type        = string
}

variable "ecr_repo_arn" {
  description = "ARN of the ECR repository the deploy role can push to"
  type        = string
}

variable "tags" {
  type    = map(string)
  default = {}
}
