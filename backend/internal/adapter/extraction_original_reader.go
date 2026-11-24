package adapter

import (
	"context"
	"errors"
	"io"
	"os"
)

type TeacherExtractionOriginalReader struct{ Root string }

func (r TeacherExtractionOriginalReader) Read(ctx context.Context, key string, limit int64) ([]byte, error) {
	unavailable := errors.New("extraction original unavailable")
	if ctx.Err() != nil || limit < 1 || limit > (25<<20)+1 {
		return nil, unavailable
	}
	if _, err := teacherOriginalPath(r.Root, key); err != nil {
		return nil, unavailable
	}
	root, err := os.OpenRoot(r.Root)
	if err != nil {
		return nil, unavailable
	}
	defer root.Close()
	f, err := root.Open(key)
	if err != nil {
		return nil, unavailable
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, unavailable
	}
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil || ctx.Err() != nil {
		return nil, unavailable
	}
	return data, nil
}
