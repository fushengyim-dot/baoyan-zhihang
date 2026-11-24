CREATE TABLE IF NOT EXISTS mcp_servers (
  id CHAR(36) NOT NULL PRIMARY KEY,
  teacher_id VARCHAR(64) NOT NULL,
  name VARCHAR(64) NOT NULL,
  base_url VARCHAR(255) NOT NULL,
  token_cipher VARBINARY(512) NULL,
  has_token TINYINT(1) NOT NULL DEFAULT 0,
  connected TINYINT(1) NOT NULL DEFAULT 0,
  tools JSON NOT NULL,
  connected_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL,
  UNIQUE KEY uniq_mcp_server (teacher_id, name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS mcp_tool_calls (
  id CHAR(36) NOT NULL PRIMARY KEY,
  actor_id VARCHAR(64) NOT NULL,
  actor_role VARCHAR(16) NOT NULL,
  server_id CHAR(36) NULL,
  server_name VARCHAR(64) NOT NULL,
  tool VARCHAR(64) NOT NULL,
  status VARCHAR(16) NOT NULL,
  session_id CHAR(36) NULL,
  turn INT NOT NULL DEFAULT 0,
  detail VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL,
  KEY idx_mcp_call_actor (actor_id, created_at),
  KEY idx_mcp_call_server (server_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
