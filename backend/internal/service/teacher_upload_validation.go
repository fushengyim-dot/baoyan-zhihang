package service

import (
	"bytes"
	"image/png"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func validateTeacherUpload(in TeacherUploadInput) (string, error) {
	if !utf8.ValidString(in.Title) || !utf8.ValidString(in.FileName) || in.TeacherID == "" || len(in.Key) < 1 || len(in.Key) > 128 || utf8.RuneCountInString(strings.TrimSpace(in.Title)) < 1 || utf8.RuneCountInString(in.Title) > 200 || len(in.FileName) < 1 || len(in.FileName) > 255 || strings.ContainsAny(in.FileName, "/\\\x00\r\n") || len(in.Data) < 1 || len(in.Data) > 25<<20 {
		return "", ErrUploadInvalid
	}
	for _, c := range in.Key {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return "", ErrUploadInvalid
		}
	}
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(in.FileName)), ".")
	if !teacherUploadFormat(format) {
		return "", ErrUploadInvalid
	}
	var err error
	if format == "xlsx" && !bytes.HasPrefix(in.Data, []byte("PK\x03\x04")) {
		return "", ErrUploadInvalid
	}
	if format == "png" {
		cfg, e := png.DecodeConfig(bytes.NewReader(in.Data))
		if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 10000 || cfg.Height > 10000 || int64(cfg.Width)*int64(cfg.Height) > 25000000 {
			return "", ErrUploadInvalid
		}
		if _, err = png.Decode(bytes.NewReader(in.Data)); err != nil {
			return "", ErrUploadInvalid
		}
	}
	return format, nil
}

func teacherUploadFormat(format string) bool {
	switch format {
	case "png", "pdf", "docx", "xlsx", "md", "txt", "csv":
		return true
	}
	return false
}
