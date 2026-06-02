terraform {
  backend "s3" {
    bucket         = "roastery-terraform-state-244686897773"
    key            = "envs/dev/terraform.tfstate"
    region         = "us-east-1"
    dynamodb_table = "roastery-tf-lock"
    encrypt        = true
  }
}
