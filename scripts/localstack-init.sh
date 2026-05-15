#!/bin/sh
set -e

ENDPOINT=http://localstack:4566
REGION=us-east-1

# S3 bucket for product images
aws --endpoint-url=$ENDPOINT s3 mb s3://product-images --region $REGION 2>/dev/null || true
echo "S3 bucket ready"

# Bucket CORS — browser PUT from the Next.js dev app
aws --endpoint-url=$ENDPOINT s3api put-bucket-cors \
  --bucket product-images \
  --cors-configuration '{
    "CORSRules": [{
      "AllowedOrigins": ["http://localhost:3000"],
      "AllowedMethods": ["PUT","GET","HEAD"],
      "AllowedHeaders": ["*"],
      "ExposeHeaders": ["ETag"],
      "MaxAgeSeconds": 300
    }]
  }'
echo "S3 bucket CORS configured"

# Cognito is intentionally not provisioned here:
# LocalStack community edition does not support cognito-idp (Pro feature).
# Local dev runs the frontend with NEXT_PUBLIC_AUTH_MODE=stub and the backend with COGNITO_ISSUER="".
# Real Cognito is provisioned by Terraform for prod deploys.

echo "LocalStack init complete"
