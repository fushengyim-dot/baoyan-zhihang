package adapter

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var n3Migrations embed.FS

func MigrateN3(ctx context.Context, db *sql.DB) error {
	for {
		if err := db.PingContext(ctx); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("database migration readiness timeout")
		case <-time.After(250 * time.Millisecond):
		}
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(32) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		return fmt.Errorf("migration failed")
	}
	for _, migration := range []struct{ version, file string }{{"001_n3_location", "migrations/001_n3_location.sql"}, {"002_local_account_auth", "migrations/002_local_account_auth.sql"}, {"004_teacher_source_documents", "migrations/004_teacher_source_documents.sql"}, {"005_teacher_document_reviews", "migrations/005_teacher_document_reviews.sql"}, {"006_teacher_document_revisions", "migrations/006_teacher_document_revisions.sql"}, {"007_teacher_extraction", "migrations/007_teacher_extraction.sql"}, {"008_student_volunteer_plans", "migrations/008_student_volunteer_plans.sql"}, {"009_student_interaction_events", "migrations/009_student_interaction_events.sql"}, {"010_teacher_program_catalog", "migrations/010_teacher_program_catalog.sql"}, {"011_embedding_usage_budget", "migrations/011_embedding_usage_budget.sql"}, {"012_knowledge_chunks", "migrations/012_knowledge_chunks.sql"}, {"013_chat", "migrations/013_chat.sql"}, {"014_mcp", "migrations/014_mcp.sql"}, {"015_class_scope", "migrations/015_class_scope.sql"}, {"016_volunteer_simulation_action", "migrations/016_volunteer_simulation_action.sql"}, {"017_audit_events", "migrations/017_audit_events.sql"}, {"018_document_audience", "migrations/018_document_audience.sql"}} {
		var applied int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version=?`, migration.version).Scan(&applied); err != nil {
			return fmt.Errorf("migration failed")
		}
		if applied > 0 {
			continue
		}
		script, err := n3Migrations.ReadFile(migration.file)
		if err != nil {
			return fmt.Errorf("migration failed")
		}
		for _, statement := range strings.Split(string(script), ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if _, err := db.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("migration failed")
			}
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES (?)`, migration.version); err != nil {
			return fmt.Errorf("migration failed")
		}
	}
	return nil
}
