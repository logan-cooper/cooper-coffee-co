output "bucket_id" {
  value = aws_s3_bucket.product_images.id
}

output "bucket_arn" {
  value = aws_s3_bucket.product_images.arn
}

output "cloudfront_domain" {
  description = "CloudFront distribution domain name"
  value       = aws_cloudfront_distribution.main.domain_name
}

output "cloudfront_distribution_arn" {
  value = aws_cloudfront_distribution.main.arn
}
