-- Feature the Sumatra Mandheling (dark roast) on the home page alongside the
-- light and medium roasts, so all three house coffees are showcased.
-- A separate migration rather than editing V4: that seed is already applied,
-- and Flyway rejects checksum changes to applied migrations.
UPDATE products SET is_featured = true, updated_at = NOW()
WHERE slug = 'sumatra-mandheling';
