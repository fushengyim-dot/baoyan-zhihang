-- 018 document audience: internal teacher material must never enter a
-- student search scope. A new upload defaults to teacher, only an explicit
-- public row is published with the platform scope.
-- 注意：这里的注释不要出现分号，迁移执行器按分号切分语句，纯注释片段会执行失败。
ALTER TABLE teacher_source_documents ADD COLUMN audience VARCHAR(16) NOT NULL DEFAULT 'teacher';
