package adapter

import (
	"context"
	"database/sql"

	"group-platform/internal/repository"
)

var _ repository.TeacherVolunteerOverviewStore = N3Store{}

const teacherVolunteerSnapshotSelect = `SELECT p.account_id,COALESCE(c.username,''),p.version_no,p.created_at,p.plan_json
FROM student_volunteer_plans p
JOIN (SELECT account_id,MAX(version_no) AS version_no FROM student_volunteer_plans GROUP BY account_id) latest
 ON latest.account_id=p.account_id AND latest.version_no=p.version_no
LEFT JOIN account_credentials c ON c.account_id=p.account_id`

// TeacherVolunteerSnapshots returns the latest simulation document per student,
// newest first. It is read-only and exposes only the login name, never a secret.
func (s N3Store) TeacherVolunteerSnapshots(ctx context.Context, limit int) ([]repository.TeacherVolunteerSnapshot, error) {
	if limit < 1 || limit > 100 {
		return nil, repository.ErrNotFound
	}
	rows, err := s.DB.QueryContext(ctx, teacherVolunteerSnapshotSelect+` ORDER BY p.created_at DESC,p.account_id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]repository.TeacherVolunteerSnapshot, 0, limit)
	for rows.Next() {
		item, scanErr := scanTeacherVolunteerSnapshot(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// TeacherVolunteerSnapshot reads one student's latest simulation document.
func (s N3Store) TeacherVolunteerSnapshot(ctx context.Context, studentID string) (repository.TeacherVolunteerSnapshot, error) {
	row := s.DB.QueryRowContext(ctx, teacherVolunteerSnapshotSelect+` WHERE p.account_id=?`, studentID)
	item, err := scanTeacherVolunteerSnapshot(row)
	if err == sql.ErrNoRows {
		return repository.TeacherVolunteerSnapshot{}, repository.ErrNotFound
	}
	return item, err
}

type snapshotScanner interface {
	Scan(...any) error
}

func scanTeacherVolunteerSnapshot(row snapshotScanner) (repository.TeacherVolunteerSnapshot, error) {
	var item repository.TeacherVolunteerSnapshot
	if err := row.Scan(&item.StudentID, &item.Username, &item.Version, &item.UpdatedAt, &item.Document); err != nil {
		return repository.TeacherVolunteerSnapshot{}, err
	}
	return item, nil
}
