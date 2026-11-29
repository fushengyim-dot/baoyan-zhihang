package adapter

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"group-platform/internal/repository"
)

var _ repository.AccountStore = (*AccountStore)(nil)

type AccountStore struct {
	DB *sql.DB
	// classCache memoizes class lookups for 30s: every search otherwise costs
	// an extra round trip on the hot path, and class membership changes rarely.
	classCache sync.Map
}

type classCacheEntry struct {
	code    string
	expires time.Time
}

func duplicateUsername(err error) bool {
	var mysqlErr *mysqldriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func (s *AccountStore) RegisterStudent(ctx context.Context, id, username, passwordHash string) error {
	return s.createAccount(ctx, id, username, passwordHash, "student")
}

func (s *AccountStore) CreateTeacher(ctx context.Context, id, username, passwordHash string) error {
	return s.createAccount(ctx, id, username, passwordHash, "teacher")
}

func (s *AccountStore) createAccount(ctx context.Context, id, username, passwordHash, role string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO synthetic_accounts(id,role,active) VALUES(?,?,TRUE)`, id, role); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO account_credentials(account_id,username,password_hash) VALUES(?,?,?)`, id, username, passwordHash); err != nil {
		if duplicateUsername(err) {
			return repository.ErrUsernameTaken
		}
		return err
	}
	return tx.Commit()
}

func (s *AccountStore) CredentialByUsername(ctx context.Context, username string) (repository.AccountCredential, error) {
	return s.credential(ctx, `WHERE c.username=?`, username)
}

// ClassOf returns the account's class code, or an empty string when the account
// has no class (platform-wide).
func (s *AccountStore) ClassOf(ctx context.Context, accountID string) (string, error) {
	if os.Getenv("CLASS_CACHE_DISABLED") == "" {
		if cached, ok := s.classCache.Load(accountID); ok {
			if entry := cached.(classCacheEntry); time.Now().Before(entry.expires) {
				return entry.code, nil
			}
		}
		var code sql.NullString
		err := s.DB.QueryRowContext(ctx, `SELECT class_code FROM synthetic_accounts WHERE id=?`, accountID).Scan(&code)
		if err == sql.ErrNoRows {
			return "", repository.ErrAccountNotFound
		}
		if err != nil {
			return "", err
		}
		class := strings.TrimSpace(code.String)
		s.classCache.Store(accountID, classCacheEntry{code: class, expires: time.Now().Add(30 * time.Second)})
		return class, nil
	}
	return s.classOfUncached(ctx, accountID)
}

// classOfUncached always hits MySQL; the env switch exists so benchmarks can
// compare the same binary with and without the 30s memo.
func (s *AccountStore) classOfUncached(ctx context.Context, accountID string) (string, error) {
	var code sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT class_code FROM synthetic_accounts WHERE id=?`, accountID).Scan(&code)
	if err == sql.ErrNoRows {
		return "", repository.ErrAccountNotFound
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(code.String), nil
}

func (s *AccountStore) CredentialByID(ctx context.Context, id string) (repository.AccountCredential, error) {
	return s.credential(ctx, `WHERE c.account_id=?`, id)
}

func (s *AccountStore) credential(ctx context.Context, where string, arg string) (repository.AccountCredential, error) {
	var out repository.AccountCredential
	var active bool
	query := `SELECT a.id,c.username,a.role,c.password_hash,a.active FROM account_credentials c JOIN synthetic_accounts a ON a.id=c.account_id ` + where
	err := s.DB.QueryRowContext(ctx, query, arg).Scan(&out.ID, &out.Username, &out.Role, &out.PasswordHash, &active)
	if err == sql.ErrNoRows {
		return repository.AccountCredential{}, repository.ErrAccountNotFound
	}
	out.Active = active
	return out, err
}

func (s *AccountStore) CreateAccountSession(ctx context.Context, id, token, previousToken string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if previousToken != "" {
		if _, err = tx.ExecContext(ctx, `DELETE FROM account_sessions WHERE token_hash=?`, hashToken(previousToken)); err != nil {
			return err
		}
	}
	var active int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_credentials c JOIN synthetic_accounts a ON a.id=c.account_id WHERE c.account_id=? AND a.active=1`, id).Scan(&active); err != nil {
		return err
	}
	if active != 1 {
		return repository.ErrAccountNotFound
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO account_sessions(token_hash,account_id,created_at,expires_at) VALUES(?,?,UTC_TIMESTAMP(),UTC_TIMESTAMP()+INTERVAL 30 MINUTE)`, hashToken(token), id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *AccountStore) ResolveAccountSession(ctx context.Context, token string) (string, string, error) {
	var id, role string
	err := s.DB.QueryRowContext(ctx, `SELECT a.id,a.role FROM account_sessions s JOIN synthetic_accounts a ON a.id=s.account_id JOIN account_credentials c ON c.account_id=a.id WHERE s.token_hash=? AND s.expires_at>UTC_TIMESTAMP() AND a.active=1`, hashToken(token)).Scan(&id, &role)
	if err == sql.ErrNoRows {
		return "", "", repository.ErrAccountNotFound
	}
	return id, role, err
}

func (s *AccountStore) RevokeAccountSession(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM account_sessions WHERE token_hash=?`, hashToken(token))
	return err
}

func (s *AccountStore) RevokeAccountSessions(ctx context.Context, id string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM account_sessions WHERE account_id=?`, id)
	return err
}

func (s *AccountStore) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE account_credentials SET password_hash=? WHERE account_id=?`, passwordHash, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return repository.ErrAccountNotFound
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM account_sessions WHERE account_id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *AccountStore) ResetPassword(ctx context.Context, username, passwordHash string) error {
	var id string
	err := s.DB.QueryRowContext(ctx, `SELECT account_id FROM account_credentials WHERE username=?`, username).Scan(&id)
	if err == sql.ErrNoRows {
		return repository.ErrAccountNotFound
	}
	if err != nil {
		return err
	}
	return s.UpdatePassword(ctx, id, passwordHash)
}

func (s *AccountStore) DeleteAnyAccount(ctx context.Context, id string) error {
	result, err := s.DB.ExecContext(ctx, `DELETE FROM synthetic_accounts WHERE id=?`, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return repository.ErrAccountNotFound
	}
	return nil
}

func (s *AccountStore) DeleteAccountByUsername(ctx context.Context, username string) error {
	var id string
	err := s.DB.QueryRowContext(ctx, `SELECT account_id FROM account_credentials WHERE username=?`, username).Scan(&id)
	if err == sql.ErrNoRows {
		return repository.ErrAccountNotFound
	}
	if err != nil {
		return err
	}
	return s.DeleteAnyAccount(ctx, id)
}
