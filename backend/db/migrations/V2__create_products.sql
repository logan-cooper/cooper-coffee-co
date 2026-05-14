CREATE TABLE products (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT        NOT NULL,
    slug           TEXT        UNIQUE NOT NULL,
    origin         TEXT        NOT NULL,
    roast_level    TEXT        NOT NULL CHECK (roast_level IN ('light', 'medium', 'dark')),
    description    TEXT,
    price_cents    INT         NOT NULL CHECK (price_cents > 0),
    stock_quantity INT         NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    image_url      TEXT,
    is_featured    BOOLEAN     NOT NULL DEFAULT false,
    deleted_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
