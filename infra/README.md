# Infrastructure

All AWS infrastructure is managed by Terraform. No console clicking.

## Prerequisites

- Terraform >= 1.6
- AWS CLI configured with appropriate credentials
- SSH key pair for EC2 access

## First-time Setup

### 1. Bootstrap remote state

```bash
cd infra/bootstrap
terraform init
terraform apply -var="state_bucket_name=roastery-tf-state-YOUR_ACCOUNT_ID"
```

Note the outputs — you'll use the bucket name in step 2.

### 2. Configure the dev environment

```bash
cp infra/envs/dev/terraform.tfvars.example infra/envs/dev/terraform.tfvars
# Edit terraform.tfvars with your values
```

Update `infra/envs/dev/backend.tf` with the state bucket name from step 1.

### 3. Apply all infrastructure

```bash
cd infra/envs/dev
terraform init
terraform plan
terraform apply
```

## Outputs

After `terraform apply`, note these outputs for GitHub secrets/vars:

| Output | GitHub Secret/Var |
|---|---|
| `deploy_role_arn` | Secret: `DEPLOY_ROLE_ARN` |
| `ec2_public_ip` | Var: `EC2_IP` |
| `ecr_backend_url` | Var in deploy workflow |
| `cognito_user_pool_id` | Var: `COGNITO_USER_POOL_ID` |
| `cognito_client_id` | Var: `COGNITO_CLIENT_ID` |
| `cognito_issuer_url` | Var: `COGNITO_ISSUER` |
| `cloudfront_domain` | Var: `CLOUDFRONT_URL` |
| `db_secret_name` | Var: `DB_SECRET_NAME` |

## Module Structure

```
modules/
  vpc/       # VPC, subnets, NAT gateway
  ec2/       # EC2 instance, IAM role, security group
  rds/       # PostgreSQL RDS, security group
  s3-cdn/    # S3 bucket (private) + CloudFront OAC
  cognito/   # User pool, app client, admins group
  secrets/   # Secrets Manager for DB credentials
  ecr/       # ECR repositories
  iam-oidc/  # GitHub Actions OIDC federation
```

## Adding an Admin User

After Terraform apply, add yourself to the admins group:

```bash
aws cognito-idp admin-add-user-to-group \
  --user-pool-id <user_pool_id> \
  --username your@email.com \
  --group-name admins
```
