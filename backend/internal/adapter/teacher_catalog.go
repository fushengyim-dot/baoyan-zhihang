package adapter

import (
	"context"
	"database/sql"
	"errors"
	"group-platform/internal/repository"
	"strings"
	"time"
	"unicode/utf8"
)

type TeacherCatalogStore struct{ DB *sql.DB }

var _ repository.PositioningCatalogSearch = TeacherCatalogStore{}

const catalogColumns = `id,kind,institution,college,name,summary,source_type,source_title,source_url,source_date,status,version_no,updated_at`

func scanCatalog(row interface{ Scan(...any) error }) (repository.CatalogRecord, error) {
	var out repository.CatalogRecord
	var day sql.NullTime
	var updated time.Time
	err := row.Scan(&out.ID, &out.Kind, &out.Institution, &out.College, &out.Name, &out.Summary, &out.SourceType, &out.SourceTitle, &out.SourceURL, &day, &out.Status, &out.Version, &updated)
	if err != nil {
		return out, err
	}
	if day.Valid {
		out.SourceDate = day.Time.Format("2006-01-02")
	}
	out.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
	return out, nil
}
func catalogErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return repository.ErrCatalogNotFound
	}
	return errors.New("catalog unavailable")
}
func catalogDate(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func catalogInputArgs(in repository.CatalogInput) []any {
	return []any{in.Kind, in.Institution, in.College, in.Name, in.Summary, in.SourceType, in.SourceTitle, in.SourceURL, catalogDate(in.SourceDate)}
}

func (s TeacherCatalogStore) CreateCatalog(ctx context.Context, actor, key, hash, id string, in repository.CatalogInput) (repository.CatalogRecord, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return repository.CatalogRecord{}, catalogErr(err)
	}
	defer tx.Rollback()
	var active bool
	var role string
	if err = tx.QueryRowContext(ctx, `SELECT active,role FROM synthetic_accounts WHERE id=? FOR UPDATE`, actor).Scan(&active, &role); err != nil || !active || role != "teacher" {
		return repository.CatalogRecord{}, catalogErr(errors.New("actor unavailable"))
	}
	var priorHash string
	record, readErr := scanCatalog(tx.QueryRowContext(ctx, `SELECT `+catalogColumns+` FROM teacher_catalog_records WHERE created_by=? AND idempotency_key=?`, actor, key))
	if readErr == nil {
		if err = tx.QueryRowContext(ctx, `SELECT request_hash FROM teacher_catalog_records WHERE id=?`, record.ID).Scan(&priorHash); err != nil {
			return repository.CatalogRecord{}, catalogErr(err)
		}
		if priorHash != hash {
			return repository.CatalogRecord{}, repository.ErrCatalogIdempotencyConflict
		}
		if err = tx.Commit(); err != nil {
			return repository.CatalogRecord{}, catalogErr(err)
		}
		return record, nil
	}
	if !errors.Is(readErr, sql.ErrNoRows) {
		return repository.CatalogRecord{}, catalogErr(readErr)
	}
	args := append([]any{id}, catalogInputArgs(in)...)
	args = append(args, actor, key, hash)
	_, err = tx.ExecContext(ctx, `INSERT INTO teacher_catalog_records(id,kind,institution,college,name,summary,source_type,source_title,source_url,source_date,status,version_no,created_by,idempotency_key,request_hash) VALUES(?,?,?,?,?,?,?,?,?,?,'draft',1,?,?,?)`, args...)
	if err != nil {
		return repository.CatalogRecord{}, catalogErr(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_catalog_events(record_id,actor_id,action,version_no) VALUES(?,?,'create',1)`, id, actor); err != nil {
		return repository.CatalogRecord{}, catalogErr(err)
	}
	record, err = scanCatalog(tx.QueryRowContext(ctx, `SELECT `+catalogColumns+` FROM teacher_catalog_records WHERE id=?`, id))
	if err != nil {
		return repository.CatalogRecord{}, catalogErr(err)
	}
	if err = tx.Commit(); err != nil {
		return repository.CatalogRecord{}, catalogErr(err)
	}
	return record, nil
}
func (s TeacherCatalogStore) ListTeacherCatalog(ctx context.Context, limit int) ([]repository.CatalogRecord, error) {
	return s.list(ctx, `SELECT `+catalogColumns+` FROM teacher_catalog_records ORDER BY updated_at DESC,id LIMIT ?`, limit)
}
func (s TeacherCatalogStore) ListPublishedCatalog(ctx context.Context, limit int) ([]repository.CatalogRecord, error) {
	return s.list(ctx, `SELECT `+catalogColumns+` FROM teacher_catalog_records WHERE status='published' AND source_type<>'internal_dataset' ORDER BY kind,institution,name,id LIMIT ?`, limit)
}
func (s TeacherCatalogStore) SearchPublishedCatalog(ctx context.Context, query, kind string, limit int) ([]repository.CatalogRecord, error) {
	if limit < 1 || limit > 20 || !utf8.ValidString(query) || utf8.RuneCountInString(query) > 120 || kind != "" && kind != "institution" && kind != "program" && kind != "mentor" {
		return nil, errors.New("invalid catalog search")
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("invalid catalog search")
	}
	q := `SELECT ` + catalogColumns + ` FROM teacher_catalog_records WHERE status='published' AND source_type<>'internal_dataset' AND (?='' OR kind=?) AND LOCATE(LOWER(?),LOWER(CONCAT_WS(' ',institution,college,name,summary)))>0 ORDER BY kind,institution,name,id LIMIT ?`
	return s.listArgs(ctx, q, kind, kind, query, limit)
}
func (s TeacherCatalogStore) list(ctx context.Context, q string, limit int) ([]repository.CatalogRecord, error) {
	return s.listArgs(ctx, q, limit)
}
func (s TeacherCatalogStore) listArgs(ctx context.Context, q string, args ...any) ([]repository.CatalogRecord, error) {
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, catalogErr(err)
	}
	defer rows.Close()
	out := make([]repository.CatalogRecord, 0)
	for rows.Next() {
		item, e := scanCatalog(rows)
		if e != nil {
			return nil, catalogErr(e)
		}
		out = append(out, item)
	}
	if err = rows.Err(); err != nil {
		return nil, catalogErr(err)
	}
	return out, nil
}
func lockCatalog(ctx context.Context, tx *sql.Tx, id string) (repository.CatalogRecord, error) {
	return scanCatalog(tx.QueryRowContext(ctx, `SELECT `+catalogColumns+` FROM teacher_catalog_records WHERE id=? FOR UPDATE`, id))
}
func (s TeacherCatalogStore) UpdateCatalog(ctx context.Context, actor, id string, version int, in repository.CatalogInput) (repository.CatalogRecord, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return repository.CatalogRecord{}, catalogErr(err)
	}
	defer tx.Rollback()
	rec, err := lockCatalog(ctx, tx, id)
	if err != nil {
		return rec, catalogErr(err)
	}
	if rec.Version != version {
		return rec, repository.ErrCatalogConflict
	}
	args := append(catalogInputArgs(in), version+1, id, version)
	res, err := tx.ExecContext(ctx, `UPDATE teacher_catalog_records SET kind=?,institution=?,college=?,name=?,summary=?,source_type=?,source_title=?,source_url=?,source_date=?,status='draft',version_no=?,updated_at=CURRENT_TIMESTAMP(6) WHERE id=? AND version_no=?`, args...)
	if err != nil {
		return rec, catalogErr(err)
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return rec, repository.ErrCatalogConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_catalog_events(record_id,actor_id,action,version_no) VALUES(?,?,'update',?)`, id, actor, version+1); err != nil {
		return rec, catalogErr(err)
	}
	rec, err = lockCatalog(ctx, tx, id)
	if err != nil {
		return rec, catalogErr(err)
	}
	if err = tx.Commit(); err != nil {
		return rec, catalogErr(err)
	}
	return rec, nil
}
func (s TeacherCatalogStore) SetCatalogStatus(ctx context.Context, actor, id string, version int, publish bool) (repository.CatalogRecord, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return repository.CatalogRecord{}, catalogErr(err)
	}
	defer tx.Rollback()
	rec, err := lockCatalog(ctx, tx, id)
	if err != nil {
		return rec, catalogErr(err)
	}
	if rec.Version != version {
		return rec, repository.ErrCatalogConflict
	}
	target, action := "withdrawn", "withdraw"
	if publish {
		target, action = "published", "publish"
		if rec.Status != "draft" && rec.Status != "withdrawn" {
			return rec, repository.ErrCatalogConflict
		}
	} else if rec.Status != "published" {
		return rec, repository.ErrCatalogConflict
	}
	_, err = tx.ExecContext(ctx, `UPDATE teacher_catalog_records SET status=?,version_no=version_no+1,updated_at=CURRENT_TIMESTAMP(6) WHERE id=? AND version_no=?`, target, id, version)
	if err != nil {
		return rec, catalogErr(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_catalog_events(record_id,actor_id,action,version_no) VALUES(?,?,?,?)`, id, actor, action, version+1); err != nil {
		return rec, catalogErr(err)
	}
	rec, err = lockCatalog(ctx, tx, id)
	if err != nil {
		return rec, catalogErr(err)
	}
	if err = tx.Commit(); err != nil {
		return rec, catalogErr(err)
	}
	return rec, nil
}
