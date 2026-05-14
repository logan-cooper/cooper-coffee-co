terraform {
  backend "s3" {
    # Fill in after running infra/bootstrap
    # bucket         = "your-roastery-tf-state-bucket"
    # key            = "envs/dev/terraform.tfstate"
    # region         = "us-east-1"
    # dynamodb_table = "roastery-tf-lock"
    # encrypt        = true
  }
}
