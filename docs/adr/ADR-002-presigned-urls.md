# ADR-002: Pre-signed S3 URLs for Image Upload

**Status:** Accepted  
**Date:** 2025-01-15

## Context

Product images need to be uploaded by admins and stored in S3. Two approaches exist:

1. **Proxy through backend**: Admin → backend → S3. The Go server receives the multipart upload, buffers it, and forwards to S3.
2. **Pre-signed PUT URL**: Admin → backend (for URL only) → direct PUT to S3. Image bytes never touch the backend.

## Decision

Use S3 pre-signed PUT URLs. The flow:

1. Admin calls `POST /products/:id/image` with `{"content_type": "image/jpeg"}`.
2. Backend generates a pre-signed S3 `PutObject` URL valid for **5 minutes**.
3. Backend returns `{ upload_url, image_url }` — `image_url` is the CloudFront URL for the object.
4. Frontend PUTs the file bytes directly to S3 using the pre-signed URL.
5. Frontend calls `PUT /products/:id` with `{ image_url }` to save the final URL to the product record.

The S3 bucket is private. Images are only accessible via CloudFront with OAC — direct S3 URLs return 403.

## Consequences

**Positive:**
- **Zero memory pressure on the backend.** A 5MB JPEG upload never loads into Go's heap. The backend handles only a small JSON payload.
- **No bandwidth cost.** Image bytes go client → S3 directly. The EC2 instance doesn't forward them.
- **S3 handles large files natively.** S3 supports chunked uploads and retries. A backend proxy would need to implement or ignore these.
- **Simpler backend.** No `io.Copy`, no multipart form parsing, no S3 streaming code.
- **Time-limited.** Pre-signed URLs expire in 5 minutes. An attacker who intercepts a URL cannot use it indefinitely.
- **Content-type restriction.** The backend sets `Content-Type` in the presign input, so S3 only accepts `image/jpeg` or `image/png` from that URL.

**Negative:**
- Two-step upload flow (get URL, then PUT). The frontend must handle partial failure (got URL, upload failed; or upload succeeded but backend save failed).
- 5-minute window means the presign URL expires if the admin is slow. We accept this — the admin can retry.
- We cannot virus-scan images before they land in S3. Accepted for Phase 1 (CloudFront serves them to customers, not directly to admins).

## Alternatives Rejected

**Backend proxy (`multipart/form-data` through Go):**  
Rejected. The EC2 t3.micro has 1GB RAM. A small burst of concurrent image uploads would exhaust memory. More importantly, it adds unnecessary complexity: the backend becomes a bandwidth bottleneck for data it has no business processing.

**Public S3 bucket:**  
Rejected. Allowing direct S3 URL access would bypass CloudFront caching, expose the bucket structure, and prevent future access control changes without modifying all product `image_url` values.
