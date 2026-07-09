CREATE TABLE orders (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_sub        TEXT        NOT NULL,
    total_cents     INT         NOT NULL CHECK (total_cents > 0),
    status          TEXT        NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
    idempotency_key TEXT        NOT NULL,
    request_hash    TEXT        NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- One order per (user, idempotency key): retries and double-clicks that
    -- resend the same key can never create a second order.
    CONSTRAINT orders_user_idempotency_key UNIQUE (user_sub, idempotency_key)
);

CREATE TABLE order_items (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id         UUID NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id       UUID NOT NULL REFERENCES products (id),
    quantity         INT  NOT NULL CHECK (quantity > 0),
    unit_price_cents INT  NOT NULL CHECK (unit_price_cents > 0),
    line_total_cents INT  NOT NULL CHECK (line_total_cents > 0)
);

-- Order history lookups per user
CREATE INDEX idx_orders_user_created ON orders (user_sub, created_at DESC);

-- Line-item lookups per order
CREATE INDEX idx_order_items_order ON order_items (order_id);
