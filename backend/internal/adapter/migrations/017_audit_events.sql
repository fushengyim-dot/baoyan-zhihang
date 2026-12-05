-- 017 audit events: persist the audit line the middleware already logs so the
-- teacher can query a real record instead of tailing stdout. Only metadata is
-- stored: no request body, no password, no session token.
CREATE TABLE IF NOT EXISTS audit_events (
  id CHAR(36) CHARACTER SET ascii COLLATE ascii_general_ci PRIMARY KEY,
  request_id VARCHAR(64) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT '',
  actor VARCHAR(64) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT 'anonymous',
  actor_role VARCHAR(16) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT '',
  action VARCHAR(16) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT '',
  target VARCHAR(255) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT '',
  result VARCHAR(16) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT '',
  status INT NOT NULL DEFAULT 0,
  skill VARCHAR(64) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT '',
  tokens VARCHAR(32) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL DEFAULT '',
  duration_ms BIGINT NOT NULL DEFAULT 0,
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  INDEX idx_audit_events_created (created_at),
  INDEX idx_audit_events_actor (actor),
  INDEX idx_audit_events_result (result)
);
