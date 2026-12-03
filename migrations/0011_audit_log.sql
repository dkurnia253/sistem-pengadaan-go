CREATE TABLE IF NOT EXISTS cdt.audit_log (
    id          BIGSERIAL PRIMARY KEY,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    user_id     BIGINT REFERENCES cdt.users(id) ON DELETE SET NULL,
    action      VARCHAR(100) NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    entity_id   BIGINT,
    reason      TEXT,
    before_data JSONB,
    after_data  JSONB,
    ip_address  INET
);

CREATE INDEX IF NOT EXISTS idx_audit_log_entity
    ON cdt.audit_log (entity_type, entity_id);

CREATE INDEX IF NOT EXISTS idx_audit_log_occurred_at
    ON cdt.audit_log (occurred_at DESC);
