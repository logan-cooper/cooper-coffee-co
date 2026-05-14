# ADR-001: Cursor-based Pagination

**Status:** Accepted  
**Date:** 2025-01-15

## Context

The product catalog needs a paginated list endpoint (`GET /products`). Two standard approaches exist:

- **Offset pagination**: `LIMIT n OFFSET m` — skip `m` rows, return the next `n`
- **Cursor pagination**: `WHERE id > $cursor ORDER BY id LIMIT n` — start after a known record

This is a product catalog that an admin actively manages: products are created, soft-deleted, and had their sort order potentially change between a customer's page 1 and page 2 fetches.

## Decision

Use cursor-based pagination with UUIDs as the cursor.

The cursor is the `id` of the last item seen on the previous page. The next page query is:

```sql
SELECT ... FROM products
WHERE deleted_at IS NULL
  AND ($cursor IS NULL OR id > $cursor)
ORDER BY id ASC
LIMIT $limit + 1
```

If `len(results) == limit + 1`, pop the last item and return `next_cursor = last_id`. The client passes `?cursor=<uuid>` to fetch the next page.

## Consequences

**Positive:**
- Correct under concurrent writes: if a product is inserted between page 1 and page 2 fetches, no row is duplicated or skipped. The cursor acts as a stable position marker.
- Constant-time regardless of page depth: `WHERE id > $cursor` uses the primary key index. Offset pagination degrades to O(n) for deep pages.
- Simple implementation: one extra row fetched determines whether there is a next page.

**Negative:**
- No random page access: clients cannot jump to "page 5". They must walk forward from cursor.
- Not useful if the UI requires a total count or a "page X of Y" indicator. We've accepted this tradeoff since the catalog uses an infinite-scroll pattern.
- Requires a stable, monotonically-orderable sort key. We use UUID `id` which is set at insert time and never changes. UUID v4 is not monotonic by definition, but since we only append, `id > cursor ORDER BY id` is semantically equivalent to "inserted after cursor."

## Alternatives Rejected

**Offset pagination (`LIMIT n OFFSET m`):**  
Rejected because a product inserted on the DB between two fetches shifts every subsequent row by 1, causing a duplicate (item N appears on both page 1 and page 2) or a skip (item N+1 never appears). This is a correctness issue, not just performance. For a store owner adding products while a customer is browsing, this would happen regularly.

**Keyset pagination with `created_at`:**  
Considered, but `created_at` can have ties (two products inserted in the same millisecond). UUID `id` is guaranteed unique, making it the correct primary cursor key.
