resource "aws_secretsmanager_secret" "db" {
  name                    = "${var.project}/${var.environment}/db-url"
  description             = "PostgreSQL connection URL for ${var.project}"
  recovery_window_in_days = 0

  tags = var.tags
}

resource "aws_secretsmanager_secret_version" "db" {
  secret_id = aws_secretsmanager_secret.db.id
  secret_string = jsonencode({
    url = "postgres://${var.db_username}:${var.db_password}@${var.db_endpoint}/${var.db_name}?sslmode=require"
  })
}
