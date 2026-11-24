CREATE TABLE IF NOT EXISTS student_interaction_events (
 id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
 account_id VARCHAR(36) NOT NULL,
 event_type VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 record_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NULL,
 version_no INT NULL,
 result_count SMALLINT UNSIGNED NULL,
 idempotency_key VARCHAR(128) CHARACTER SET ascii COLLATE ascii_bin NULL,
 request_hash CHAR(64) CHARACTER SET ascii NULL,
 created_at TIMESTAMP(6) NOT NULL,
 INDEX idx_student_interaction_latest(account_id,created_at DESC,id),
 UNIQUE KEY uq_student_interaction_idempotency(account_id,idempotency_key),
 CHECK (event_type IN ('profile_saved','positioning_generated','volunteer_plan_saved','information_search_completed')),
 CHECK (
  (event_type='information_search_completed' AND record_id IS NULL AND version_no IS NULL AND result_count IS NOT NULL AND result_count BETWEEN 0 AND 20 AND idempotency_key IS NOT NULL AND request_hash IS NOT NULL)
  OR
  (event_type IN ('profile_saved','positioning_generated','volunteer_plan_saved') AND record_id IS NOT NULL AND version_no IS NOT NULL AND version_no > 0 AND result_count IS NULL AND idempotency_key IS NULL AND request_hash IS NULL)
 ),
 CONSTRAINT fk_student_interaction_account FOREIGN KEY(account_id) REFERENCES synthetic_accounts(id) ON DELETE CASCADE
);
