-- 018 document audience: internal teacher material must never enter a student
-- search scope. A new upload defaults to 'teacher'; only an explicit 'public'
-- row is published with the platform scope.
ALTER TABLE teacher_source_documents ADD COLUMN audience VARCHAR(16) NOT NULL DEFAULT 'teacher';
