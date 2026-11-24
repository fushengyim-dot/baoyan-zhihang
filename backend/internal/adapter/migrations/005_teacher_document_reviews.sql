CREATE TABLE IF NOT EXISTS teacher_document_reviews (
 document_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
 corrected_text MEDIUMTEXT NOT NULL,
 institution VARCHAR(160) NOT NULL,
 official_url VARCHAR(2048) NOT NULL,
 version BIGINT NOT NULL,
 status VARCHAR(16) NOT NULL,
 reviewed_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 CHECK (version > 0), CHECK (status IN ('reviewed','published','withdrawn')),
 FOREIGN KEY (document_id) REFERENCES teacher_source_documents(id)
);
CREATE TABLE IF NOT EXISTS teacher_document_chunks (
 document_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 ordinal INT NOT NULL,
 body TEXT NOT NULL,
 PRIMARY KEY(document_id,ordinal),
 FOREIGN KEY(document_id) REFERENCES teacher_source_documents(id)
);
CREATE TABLE IF NOT EXISTS teacher_document_events (
 id BIGINT AUTO_INCREMENT PRIMARY KEY,
 document_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 actor_id VARCHAR(36) NOT NULL,
 action VARCHAR(16) NOT NULL,
 version BIGINT NOT NULL,
 created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 INDEX idx_teacher_document_events(document_id,id),
 FOREIGN KEY(document_id) REFERENCES teacher_source_documents(id)
);
