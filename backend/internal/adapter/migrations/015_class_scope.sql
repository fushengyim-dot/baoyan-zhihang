-- 015 class scope: give accounts a class dimension so knowledge can be isolated
-- per class. Nullable: platform-wide accounts stay without a class.
ALTER TABLE synthetic_accounts ADD COLUMN class_code VARCHAR(32) CHARACTER SET ascii COLLATE ascii_general_ci NULL AFTER role;
CREATE INDEX idx_synthetic_accounts_class ON synthetic_accounts(class_code);
