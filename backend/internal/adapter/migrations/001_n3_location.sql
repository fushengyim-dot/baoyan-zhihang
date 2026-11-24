CREATE TABLE IF NOT EXISTS synthetic_accounts (
 id VARCHAR(36) PRIMARY KEY, role VARCHAR(16) NOT NULL, active BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, CHECK (role IN ('student','teacher'))
);
CREATE TABLE IF NOT EXISTS synthetic_sessions (
 token_hash CHAR(64) PRIMARY KEY, account_id VARCHAR(36) NOT NULL, created_at TIMESTAMP NOT NULL,
 expires_at TIMESTAMP NOT NULL, INDEX idx_sessions_account(account_id),
 CONSTRAINT fk_sessions_account FOREIGN KEY(account_id) REFERENCES synthetic_accounts(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS student_profiles (
 id VARCHAR(36) PRIMARY KEY, account_id VARCHAR(36) NOT NULL, version_no INT NOT NULL,
 profile_json JSON NOT NULL, idempotency_key VARCHAR(128) NOT NULL, request_hash CHAR(64) NOT NULL,
 created_at TIMESTAMP NOT NULL, UNIQUE KEY uq_profile_version(account_id,version_no), UNIQUE KEY uq_profile_idempotency(account_id,idempotency_key),
 CONSTRAINT fk_profiles_account FOREIGN KEY(account_id) REFERENCES synthetic_accounts(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS location_reports (
 id VARCHAR(36) PRIMARY KEY, account_id VARCHAR(36) NOT NULL, profile_id VARCHAR(36) NOT NULL,
 version_no INT NOT NULL, report_json JSON NOT NULL, evidence_json JSON NOT NULL,
 idempotency_key VARCHAR(128) NOT NULL, request_hash CHAR(64) NOT NULL, created_at TIMESTAMP NOT NULL,
 UNIQUE KEY uq_report_version(account_id,version_no), UNIQUE KEY uq_report_idempotency(account_id,idempotency_key),
 CONSTRAINT fk_reports_account FOREIGN KEY(account_id) REFERENCES synthetic_accounts(id) ON DELETE CASCADE,
 CONSTRAINT fk_reports_profile FOREIGN KEY(profile_id) REFERENCES student_profiles(id) ON DELETE CASCADE
);
INSERT IGNORE INTO synthetic_accounts(id,role) VALUES
 ('n3-student-1','student'),('n3-student-2','student'),('n3-teacher-1','teacher');
