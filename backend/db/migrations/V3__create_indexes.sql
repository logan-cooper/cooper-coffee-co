-- Slug lookups (product detail page)
CREATE INDEX idx_products_slug ON products (slug) WHERE deleted_at IS NULL;

-- Cursor-based pagination (primary sort key)
CREATE INDEX idx_products_id_active ON products (id) WHERE deleted_at IS NULL;

-- Roast level filter
CREATE INDEX idx_products_roast_level ON products (roast_level) WHERE deleted_at IS NULL;

-- Featured products (home page query)
CREATE INDEX idx_products_featured ON products (is_featured) WHERE deleted_at IS NULL AND is_featured = true;

-- Admin: listing including soft-deleted (no partial filter)
CREATE INDEX idx_products_created_at ON products (created_at DESC);
