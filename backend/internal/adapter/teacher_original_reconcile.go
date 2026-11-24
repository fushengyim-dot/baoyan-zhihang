package adapter

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// CheckTeacherOriginal reads only; missing references never authorize deletion.
func CheckTeacherOriginal(ctx context.Context, db *sql.DB, root, key string) error {
	path, err := teacherOriginalPath(root, key)
	if err != nil || db == nil {
		return errors.New("original verification unavailable")
	}
	var expected string
	var size int64
	err = db.QueryRowContext(ctx, `SELECT sha256,size_bytes FROM teacher_source_documents WHERE file_key=?`, key).Scan(&expected, &size)
	if errors.Is(err, sql.ErrNoRows) {
		err = db.QueryRowContext(ctx, `SELECT JSON_UNQUOTE(JSON_EXTRACT(metadata,'$.SHA256')),CAST(JSON_UNQUOTE(JSON_EXTRACT(metadata,'$.SizeBytes')) AS UNSIGNED) FROM teacher_extraction_tasks WHERE id=?`, key).Scan(&expected, &size)
	}
	if err != nil {
		return errors.New("original reference unavailable")
	}
	if size < 1 || size > 25<<20 {
		return errors.New("original metadata invalid")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("original unavailable")
	}
	f, err := os.Open(path)
	if err != nil {
		return errors.New("original unavailable")
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, (25<<20)+1))
	if err != nil || n != size || hex.EncodeToString(h.Sum(nil)) != expected {
		return errors.New("original integrity mismatch")
	}
	return ctx.Err()
}

type OriginalReconciliation struct {
	Key   string `json:"id"`
	State string `json:"state"`
}

// ReconcileTeacherOriginals inventories both database references and files.
// It never removes an unreferenced file: it may represent an uncertain commit.
func ReconcileTeacherOriginals(ctx context.Context, db *sql.DB, root string) ([]OriginalReconciliation, error) {
	if db == nil || !filepath.IsAbs(root) {
		return nil, errors.New("reconciliation unavailable")
	}
	rows, err := db.QueryContext(ctx, `SELECT file_key FROM teacher_source_documents UNION SELECT id AS file_key FROM teacher_extraction_tasks ORDER BY file_key`)
	if err != nil {
		return nil, errors.New("reconciliation unavailable")
	}
	known := map[string]bool{}
	var keys []string
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			rows.Close()
			return nil, errors.New("reconciliation unavailable")
		}
		known[key] = true
		keys = append(keys, key)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, errors.New("reconciliation unavailable")
	}
	report := make([]OriginalReconciliation, 0, len(keys))
	for _, key := range keys {
		state := "intact"
		if err = CheckTeacherOriginal(ctx, db, root, key); err != nil {
			state = "unverified"
		}
		report = append(report, OriginalReconciliation{key, state})
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, errors.New("reconciliation unavailable")
	}
	for _, entry := range entries {
		key := entry.Name()
		if _, err = teacherOriginalPath(root, key); err != nil {
			continue
		}
		if !known[key] {
			report = append(report, OriginalReconciliation{key, "unreferenced-retained"})
		}
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	return report, nil
}
