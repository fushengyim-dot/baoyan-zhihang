CREATE TABLE IF NOT EXISTS teacher_document_revisions (
 document_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 version BIGINT NOT NULL,
 corrected_text MEDIUMTEXT NOT NULL,
 institution VARCHAR(160) NOT NULL,
 official_url VARCHAR(2048) NOT NULL,
 created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 PRIMARY KEY(document_id,version),
 FOREIGN KEY(document_id) REFERENCES teacher_source_documents(id)
);

CREATE TABLE IF NOT EXISTS teacher_document_publication (
 document_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
 version BIGINT NOT NULL,
 FOREIGN KEY(document_id,version) REFERENCES teacher_document_revisions(document_id,version)
);
INSERT IGNORE INTO teacher_document_revisions(document_id,version,corrected_text,institution,official_url)
 SELECT document_id,version,corrected_text,institution,official_url FROM teacher_document_reviews;
INSERT IGNORE INTO teacher_document_publication(document_id,version)
 SELECT document_id,version FROM teacher_document_reviews WHERE status='published';
