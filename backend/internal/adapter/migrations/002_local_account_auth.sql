CREATE TABLE IF NOT EXISTS account_credentials (
 account_id VARCHAR(36) PRIMARY KEY,
 username VARCHAR(32) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL,
 password_hash VARCHAR(255) CHARACTER SET ascii NOT NULL,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 UNIQUE KEY uq_account_credentials_username(username),
 CONSTRAINT fk_account_credentials_account FOREIGN KEY(account_id) REFERENCES synthetic_accounts(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS account_sessions (
 token_hash CHAR(64) PRIMARY KEY,
 account_id VARCHAR(36) NOT NULL,
 created_at TIMESTAMP NOT NULL,
 expires_at TIMESTAMP NOT NULL,
 INDEX idx_account_sessions_account(account_id),
 CONSTRAINT fk_account_sessions_account FOREIGN KEY(account_id) REFERENCES synthetic_accounts(id) ON DELETE CASCADE
);
