CREATE TABLE IF NOT EXISTS teacher_extraction_tasks (
 id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
 teacher_id VARCHAR(36) NOT NULL,
 idempotency_key VARCHAR(128) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 request_hash CHAR(64) CHARACTER SET ascii NOT NULL,
 metadata JSON NOT NULL,
 state VARCHAR(16) CHARACTER SET ascii NOT NULL DEFAULT 'pending',
 attempts TINYINT UNSIGNED NOT NULL DEFAULT 0,
 retry_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 lease_token CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
 lease_until TIMESTAMP(6) NULL,
 failure_code VARCHAR(32) CHARACTER SET ascii NOT NULL DEFAULT '',
 created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 UNIQUE KEY uq_extraction_actor_key(teacher_id,idempotency_key),
 INDEX idx_extraction_recovery(state,retry_at,lease_until,id),
 CHECK (state IN ('pending','processing','succeeded','failed')),
 CHECK (attempts <= 5)
);
CREATE TABLE IF NOT EXISTS teacher_extraction_outbox (
 task_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
 generation BIGINT UNSIGNED NOT NULL DEFAULT 1,
 available_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 dispatched_at TIMESTAMP(6) NULL,
 relay_token CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL,
 relay_until TIMESTAMP(6) NULL,
 INDEX idx_extraction_outbox_due(dispatched_at,available_at,relay_until,task_id),
 CONSTRAINT fk_extraction_outbox_task FOREIGN KEY(task_id) REFERENCES teacher_extraction_tasks(id),
 CHECK (generation >= 1)
);
