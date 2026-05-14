# ADR-003: Soft Deletes via `deleted_at`

**Status:** Accepted  
**Date:** 2025-01-15

## Context

Admins need to remove products from the storefront. In Phase 1 we have a pure product catalog — no order table yet. However, we're building toward Phase 2 which will add orders. Once orders exist, a product record that was hard-deleted becomes an orphaned FK reference.

The question is: should `DELETE /products/:id` physically remove the row, or mark it as deleted?

## Decision

Use a nullable `deleted_at TIMESTAMPTZ` column. A `NULL` value means the product is active. A non-null timestamp means it was soft-deleted.

```sql
UPDATE products
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
```

All public queries filter on `WHERE deleted_at IS NULL`. Admin queries can optionally show soft-deleted products (e.g., the admin table shows them with strikethrough).

Partial indexes are defined on `(id) WHERE deleted_at IS NULL` and `(slug) WHERE deleted_at IS NULL` to keep query plans tight.

## Consequences

**Positive:**
- **FK safety**: When orders are added in Phase 2, order line items can FK reference `products.id` without risk of the target row disappearing. An order for "Ethiopia Yirgacheffe" remains legible even after the product is removed from the catalog.
- **Audit trail**: The timestamp tells us exactly when a product was removed. Useful for support tickets ("was this available on date X?").
- **Recoverable**: A soft-deleted product can be restored by nulling `deleted_at`. No need to re-enter all fields.
- **Simple**: One column, one `WHERE` clause added to active queries. No separate archive table.

**Negative:**
- Queries must consistently apply `WHERE deleted_at IS NULL`. A missed filter returns ghost products. We mitigate this by putting the filter inside the `Repository` layer — callers never write raw SQL.
- Slug uniqueness must be managed carefully. A soft-deleted product with slug "ethiopia-yirgacheffe" would block creating a new active product with the same slug unless the UNIQUE constraint is partial. Our current schema has `UNIQUE(slug)` — if slug reuse after deletion is needed, we'd change this to a partial index.

## Alternatives Rejected

**Hard delete:**  
Rejected because of FK risk in Phase 2. Even in Phase 1, hard deletion is irreversible — a mis-click by the admin permanently loses product data, images notwithstanding. The recovery path for hard deletes ("restore from a DB backup") is operationally expensive.

**Move to archive table:**  
Rejected. Maintaining two tables with identical schemas adds migration risk and complexity. `deleted_at` achieves the same goal with a single nullable column.

**Status enum (`active` | `archived`):**  
Considered as an alternative to `deleted_at`. Rejected because a timestamp is strictly more informative than a boolean status — we get both the "is deleted" check and the "when was it deleted" fact from a single column.
