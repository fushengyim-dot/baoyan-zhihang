CREATE TABLE IF NOT EXISTS student_volunteer_plans (
 id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
 account_id VARCHAR(36) NOT NULL,
 version_no INT NOT NULL,
 plan_json JSON NOT NULL,
 idempotency_key VARCHAR(128) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 request_hash CHAR(64) CHARACTER SET ascii NOT NULL,
 created_at TIMESTAMP(6) NOT NULL,
 UNIQUE KEY uq_volunteer_plan_version(account_id,version_no),
 UNIQUE KEY uq_volunteer_plan_idempotency(account_id,idempotency_key),
 INDEX idx_volunteer_plan_latest(account_id,version_no DESC),
 CHECK (version_no > 0),
 CONSTRAINT fk_volunteer_plan_account FOREIGN KEY(account_id) REFERENCES synthetic_accounts(id) ON DELETE CASCADE
);
