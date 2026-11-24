CREATE TABLE IF NOT EXISTS embedding_daily_usage (
 usage_day DATE NOT NULL PRIMARY KEY,
 committed_tokens BIGINT UNSIGNED NOT NULL DEFAULT 0,
 reserved_tokens BIGINT UNSIGNED NOT NULL DEFAULT 0,
 updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
 CHECK (committed_tokens >= 0),
 CHECK (reserved_tokens >= 0)
);

CREATE TABLE IF NOT EXISTS embedding_usage_reservations (
 request_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
 usage_day DATE NOT NULL,
 reserved_tokens INT UNSIGNED NOT NULL,
 actual_tokens INT UNSIGNED NULL,
 status VARCHAR(12) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT 'reserved',
 expires_at DATETIME(6) NOT NULL,
 created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
 INDEX idx_embedding_reservation_expiry(usage_day,status,expires_at),
 CONSTRAINT fk_embedding_reservation_day FOREIGN KEY(usage_day) REFERENCES embedding_daily_usage(usage_day) ON DELETE CASCADE,
 CHECK (reserved_tokens > 0),
 CHECK (actual_tokens IS NULL OR actual_tokens <= reserved_tokens),
 CHECK (status IN ('reserved','committed','released'))
);
