CREATE TABLE IF NOT EXISTS assistant_prompts (
  id CHAR(36) NOT NULL PRIMARY KEY,
  teacher_id VARCHAR(64) NOT NULL,
  version INT NOT NULL,
  body TEXT NOT NULL,
  created_at DATETIME(3) NOT NULL,
  active TINYINT(1) NOT NULL DEFAULT 1,
  UNIQUE KEY uniq_assistant_prompt (teacher_id, version),
  KEY idx_assistant_prompt_active (teacher_id, active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS assistant_skills (
  id CHAR(36) NOT NULL PRIMARY KEY,
  teacher_id VARCHAR(64) NOT NULL,
  name VARCHAR(64) NOT NULL,
  category VARCHAR(32) NOT NULL DEFAULT 'guidance',
  description TEXT NOT NULL,
  body TEXT NOT NULL,
  tools JSON NOT NULL,
  version INT NOT NULL,
  active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL,
  UNIQUE KEY uniq_assistant_skill (teacher_id, name, version),
  KEY idx_assistant_skill_active (teacher_id, active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS chat_sessions (
  id CHAR(36) NOT NULL PRIMARY KEY,
  student_id VARCHAR(64) NOT NULL,
  title VARCHAR(120) NOT NULL,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  KEY idx_chat_session_student (student_id, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS chat_messages (
  id CHAR(36) NOT NULL PRIMARY KEY,
  session_id CHAR(36) NOT NULL,
  sequence INT NOT NULL,
  role VARCHAR(16) NOT NULL,
  body MEDIUMTEXT NOT NULL,
  citations JSON NOT NULL,
  status VARCHAR(16) NOT NULL,
  created_at DATETIME(3) NOT NULL,
  UNIQUE KEY uniq_chat_message (session_id, sequence),
  KEY idx_chat_message_session (session_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
