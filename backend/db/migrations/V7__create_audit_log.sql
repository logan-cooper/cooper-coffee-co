-- Append-only audit log: every INSERT/UPDATE/DELETE on the business tables is
-- recorded by row-level triggers with the full old/new row as JSONB. Because
-- the log is written by triggers inside the same transaction as the change,
-- it cannot drift from the data, and no write path (app, psql, seed script)
-- can bypass it.

CREATE TABLE audit_log (
    id          BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    table_name  TEXT        NOT NULL,
    action      TEXT        NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    row_id      UUID        NOT NULL,
    -- Who and which request caused the change. Stamped by the app via
    -- set_config('app.user_sub'/'app.request_id', ..., is_local => true);
    -- NULL for out-of-band changes (psql, migrations).
    actor_sub   TEXT,
    request_id  TEXT,
    old_data    JSONB,
    new_data    JSONB
);

CREATE INDEX idx_audit_log_row ON audit_log (table_name, row_id, occurred_at DESC);
CREATE INDEX idx_audit_log_occurred ON audit_log (occurred_at DESC);

CREATE FUNCTION audit_row_change() RETURNS trigger AS $$
BEGIN
    INSERT INTO audit_log (table_name, action, row_id, actor_sub, request_id, old_data, new_data)
    VALUES (
        TG_TABLE_NAME,
        TG_OP,
        CASE WHEN TG_OP = 'DELETE' THEN OLD.id ELSE NEW.id END,
        NULLIF(current_setting('app.user_sub', true), ''),
        NULLIF(current_setting('app.request_id', true), ''),
        CASE WHEN TG_OP IN ('UPDATE', 'DELETE') THEN to_jsonb(OLD) END,
        CASE WHEN TG_OP IN ('INSERT', 'UPDATE') THEN to_jsonb(NEW) END
    );
    RETURN NULL; -- AFTER trigger: return value is ignored
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_products    AFTER INSERT OR UPDATE OR DELETE ON products    FOR EACH ROW EXECUTE FUNCTION audit_row_change();
CREATE TRIGGER audit_orders      AFTER INSERT OR UPDATE OR DELETE ON orders      FOR EACH ROW EXECUTE FUNCTION audit_row_change();
CREATE TRIGGER audit_order_items AFTER INSERT OR UPDATE OR DELETE ON order_items FOR EACH ROW EXECUTE FUNCTION audit_row_change();
CREATE TRIGGER audit_users       AFTER INSERT OR UPDATE OR DELETE ON users       FOR EACH ROW EXECUTE FUNCTION audit_row_change();

-- Enforce append-only in the database itself: any UPDATE or DELETE against
-- audit_log fails, regardless of who runs it or from where.
CREATE FUNCTION audit_log_append_only() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'audit_log is append-only: % is not allowed', TG_OP;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_log_no_mutation
    BEFORE UPDATE OR DELETE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION audit_log_append_only();
