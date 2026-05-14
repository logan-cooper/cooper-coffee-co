# Cooper Coffee Co.

A production-quality e-commerce storefront for a specialty coffee roasting business. Built as a portfolio project demonstrating senior-level system design, clean Go architecture, and AWS deployment best practices.

## What This Is

Small-batch roasted coffee, sold online. Customers browse the catalog and create accounts. The owner manages inventory and products through a protected admin interface. Images are served from CloudFront backed by a private S3 bucket. Auth is Cognito. Everything runs on AWS free-tier infrastructure managed by Terraform.

## Architecture

```
                         ┌─────────────────────────────────────────┐
                         │               AWS Cloud                  │
                         │                                          │
  Browser ──HTTPS──► CloudFront ──► Next.js (EC2 t3.micro)         │
                         │               │                          │
                         │               │ REST API                 │
                         │               ▼                          │
                         │         Go Backend (EC2 t3.micro)        │
                         │          ├─ JWT (Cognito JWKS)           │
                         │          ├─ pgx → RDS PostgreSQL         │
                         │          └─ S3 Pre-signed PUT URLs        │
                         │                                          │
  Browser ──PUT──────► S3 (private) ◄── CloudFront OAC             │
                         │         (images delivered via CDN)        │
                         │                                          │
                         │  Cognito User Pool                        │
                         │  ├─ Customer self-registration           │
                         │  └─ admins group (Terraform-managed)     │
                         │                                          │
                         │  Secrets Manager (DB credentials)        │
                         │  ECR (container images)                  │
                         │  CloudWatch Logs (structured JSON)       │
                         └─────────────────────────────────────────┘
```

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.23, chi v5, pgx v5, AWS SDK v2 |
| Frontend | Next.js 14 App Router, TypeScript, Tailwind CSS |
| Auth | AWS Cognito + AWS Amplify |
| Database | PostgreSQL 15 on RDS db.t3.micro, Flyway migrations |
| Storage | S3 (private) + CloudFront OAC |
| IaC | Terraform — VPC, EC2, RDS, S3, CloudFront, Cognito, Secrets Manager |
| CI/CD | GitHub Actions with OIDC (zero long-lived AWS keys) |
| Local Dev | Docker Compose + LocalStack |

## Local Development

**Prerequisites:** Docker, Docker Compose, Go 1.23+, Node 20+

```bash
# Clone and start everything
git clone https://github.com/logancooper/cooper-coffee-co
cd cooper-coffee-co
docker compose up --build
```

Services start on:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- PostgreSQL: localhost:5432
- LocalStack (S3 + Cognito): http://localhost:4566

Migrations run automatically via Flyway on startup. Three seed products are inserted for local testing.

**Backend only (faster iteration):**
```bash
cd backend
go mod tidy    # first run — generates go.sum
go run ./cmd/server
```

**Run tests:**
```bash
cd backend
go mod tidy
go test ./... -race
# Integration tests (repository_test.go) require Docker for testcontainers
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

## API Reference

### Public Endpoints

| Method | Path | Description |
|---|---|---|
| GET | /health | Health check with DB status |
| GET | /products | Paginated product list (cursor-based) |
| GET | /products/:id | Single product by UUID or slug |

Query params for `GET /products`: `?roast_level=light&limit=12&cursor=<uuid>`

Response format:
```json
{
  "data": [...],
  "next_cursor": "uuid-of-last-item"
}
```

### Admin Endpoints (requires `admins` Cognito group)

| Method | Path | Description |
|---|---|---|
| POST | /products | Create product |
| PUT | /products/:id | Update product |
| DELETE | /products/:id | Soft delete |
| POST | /products/:id/image | Get pre-signed S3 upload URL |

### Error Format

All errors return structured JSON:
```json
{"error": {"code": "PRODUCT_NOT_FOUND", "message": "product not found"}}
```

## Image Upload Flow

1. Admin calls `POST /products/:id/image` → receives `{ upload_url, image_url }`
2. Frontend PUTs the file directly to S3 using `upload_url` (5-minute expiry)
3. Frontend calls `PUT /products/:id` with `{ image_url }` (CloudFront URL)
4. S3 bucket is private — direct S3 URLs return 403. Images served only via CloudFront.

## Infrastructure

All AWS resources are managed by Terraform in `infra/`. See [infra/README.md](infra/README.md) for apply instructions.

**First-time setup:**
```bash
# 1. Bootstrap remote state
cd infra/bootstrap
terraform init && terraform apply

# 2. Copy example vars
cp infra/envs/dev/terraform.tfvars.example infra/envs/dev/terraform.tfvars
# Edit terraform.tfvars with your values

# 3. Apply all infrastructure
cd infra/envs/dev
terraform init && terraform apply
```

## Architecture Decision Records

| ADR | Decision |
|---|---|
| [ADR-001](docs/adr/ADR-001-cursor-pagination.md) | Cursor-based pagination over offset pagination |
| [ADR-002](docs/adr/ADR-002-presigned-urls.md) | Pre-signed S3 URLs — images bypass the backend server |
| [ADR-003](docs/adr/ADR-003-soft-deletes.md) | Soft deletes via `deleted_at` timestamp |

## Design Decisions

**Why Go?** Chi + pgx gives a clean, zero-framework-magic HTTP service with explicit error handling. The interface-driven `Repository` and `Service` layers make the business logic testable without touching the DB. Go's stdlib `log/slog` produces structured JSON logs with zero config.

**Why cursor pagination?** Offset pagination breaks under concurrent inserts — a product added between page 1 and page 2 fetches causes a duplicate or skip. UUID cursors are monotonically stable: `WHERE id > $cursor ORDER BY id` is correct regardless of concurrent writes.

**Why OIDC for CI/CD?** Long-lived AWS access keys in GitHub secrets are a supply chain risk. OIDC federation lets GitHub Actions assume an IAM role scoped to this repo and branch — no key rotation, no leaked credentials.

**Why Secrets Manager over env vars?** RDS credentials in env vars end up in Docker layers, CI logs, and container inspect output. Secrets Manager injects them at runtime via the instance role — the EC2 never has the credentials baked in.

## CI/CD

Push to `main` triggers:
1. `go test ./... -race` + `go vet`
2. Frontend type-check + lint
3. Docker build + ECR push (tagged with git SHA)
4. SSH deploy to EC2, `docker compose pull && up -d`
5. `/health` check — pipeline fails if not 200

AWS auth via OIDC. Role ARN stored as `DEPLOY_ROLE_ARN` GitHub secret. No `AWS_ACCESS_KEY_ID` anywhere.

## Security Notes

- Zero hardcoded secrets — `trufflehog` clean
- JWT validation: JWKS fetched from Cognito, cached 1 hour, RSA signature verified
- `requireAdmin` checks `cognito:groups` claim — 401 if no token, 403 if not admin
- All money stored as integer cents (never floats)
- All timestamps UTC `TIMESTAMPTZ`
- Pre-signed URLs expire in 5 minutes
- IAM roles follow least-privilege — no `*` on resources
