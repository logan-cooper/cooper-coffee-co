-- Seed data for local development only.
-- Flyway applies this in every environment unless you use a location filter.
-- For prod, skip this file by configuring: flyway.locations=filesystem:migrations
-- or by using a separate seed location for dev.

INSERT INTO products (name, slug, origin, roast_level, description, price_cents, stock_quantity, is_featured)
VALUES
    (
        'Ethiopia Yirgacheffe',
        'ethiopia-yirgacheffe',
        'Ethiopia',
        'light',
        'Bright and floral with notes of jasmine, bergamot, and lemon zest. A classic natural process Yirgacheffe from the Gedeo Zone.',
        1895,
        48,
        true
    ),
    (
        'Colombia Huila Washed',
        'colombia-huila-washed',
        'Colombia',
        'medium',
        'Balanced and sweet with caramel, red apple, and a clean finish. Sourced from smallholder farms in Huila at 1,800–2,000m elevation.',
        1695,
        62,
        true
    ),
    (
        'Sumatra Mandheling',
        'sumatra-mandheling',
        'Indonesia',
        'dark',
        'Full body, low acidity, earthy depth with dark chocolate and cedar. Wet-hulled processing gives it that unmistakable Sumatran character.',
        1595,
        35,
        false
    )
ON CONFLICT (slug) DO NOTHING;
