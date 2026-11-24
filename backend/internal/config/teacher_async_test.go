package config

import (
	"path/filepath"
	"testing"
)

func TestTeacherAsyncConfigurationBoundary(t *testing.T) {
	for _, name := range []string{"default", "enabled", "invalid", "missing-auth", "missing-storage", "production"} {
		t.Run(name, func(t *testing.T) {
			m := good()
			m["APP_ENV"] = "test"
			m["ACCOUNT_AUTH_ENABLED"] = "true"
			root := t.TempDir()
			m["TEACHER_SOURCE_DIR"] = root
			m["TEACHER_OCR_EXECUTABLE"] = filepath.Join(root, "real-tesseract")
			if name != "default" {
				m["TEACHER_ASYNC_ENABLED"] = "true"
			}
			switch name {
			case "invalid":
				m["TEACHER_ASYNC_ENABLED"] = "yes"
			case "missing-auth":
				m["ACCOUNT_AUTH_ENABLED"] = "false"
			case "missing-storage":
				m["TEACHER_SOURCE_DIR"] = ""
			case "production":
				m["APP_ENV"] = "production"
			}
			c, e := Load(func(k string) string { return m[k] })
			good := name == "default" || name == "enabled"
			if good != (e == nil) {
				t.Fatal(e)
			}
			if e == nil && c.TeacherAsyncEnabled != (name == "enabled") {
				t.Fatal("wrong enable state")
			}
		})
	}
}
