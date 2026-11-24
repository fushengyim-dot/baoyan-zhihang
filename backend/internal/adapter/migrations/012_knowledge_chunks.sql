-- 012 knowledge chunks: traceable chunk index for lesson 4.
-- Chunk text and source offsets live only in MySQL, while Qdrant stores vectors
-- plus the chunk_id, document_id and owner_scope payload needed to return here.
CREATE TABLE IF NOT EXISTS knowledge_chunks (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  chunk_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  document_id VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  revision INT NOT NULL,
  owner_scope VARCHAR(64) NOT NULL,
  document_title VARCHAR(200) NOT NULL DEFAULT '',
  sequence INT NOT NULL,
  heading_path VARCHAR(512) NOT NULL DEFAULT '',
  body MEDIUMTEXT NOT NULL,
  start_char INT NOT NULL,
  end_char INT NOT NULL,
  index_status VARCHAR(16) NOT NULL DEFAULT 'pending',
  embedding_model VARCHAR(64) NOT NULL DEFAULT '',
  active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  PRIMARY KEY (id),
  UNIQUE KEY uk_knowledge_chunk_id (chunk_id),
  UNIQUE KEY uk_knowledge_document_sequence (document_id, revision, sequence),
  KEY idx_knowledge_scope (owner_scope, active, index_status),
  FULLTEXT KEY ft_knowledge_body (body) WITH PARSER ngram
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
