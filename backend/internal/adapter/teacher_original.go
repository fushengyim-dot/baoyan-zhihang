package adapter

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type TeacherOriginalStager struct{ Root string }

func (s TeacherOriginalStager) Stage(ctx context.Context, key string, data []byte) error {
	return SaveTeacherOriginal(ctx, s.Root, key, data)
}

func teacherOriginalPath(root, key string) (string, error) {
	if root == "" || len(key) != 36 {
		return "", errors.New("invalid original")
	}
	for i, r := range key {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return "", errors.New("invalid original")
			}
			continue
		}
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return "", errors.New("invalid original")
		}
	}
	return filepath.Join(root, key), nil
}

// SaveTeacherOriginal creates a private original once; an existing key is never replaced.
func SaveTeacherOriginal(ctx context.Context, root, key string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("invalid original")
	}
	path, err := teacherOriginalPath(root, key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			_ = f.Close()
			_ = os.Remove(path)
		}
	}()
	n, err := f.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return err
	}
	complete = true
	return nil
}
