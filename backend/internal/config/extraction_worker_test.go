package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractionWorkerConfigNormalFailureBoundary(t *testing.T) {
	for _, name := range []string{"valid", "production", "missing-db", "missing-password", "missing-broker", "broker-without-password", "broker-query", "invalid-port", "reserved-queue", "unsafe-queue", "relative-original", "relative-ocr"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			m := good()
			m["APP_ENV"] = "test"
			m["EXTRACTION_AMQP_URL"] = "amqp://synthetic:synthetic-password@127.0.0.1:5672/test"
			m["EXTRACTION_QUEUE"] = "synthetic-extraction"
			m["TEACHER_SOURCE_DIR"] = root
			m["TEACHER_OCR_EXECUTABLE"] = filepath.Join(root, "tesseract.exe")
			switch name {
			case "production":
				m["APP_ENV"] = "production"
			case "missing-db":
				m["MYSQL_DATABASE"] = ""
			case "missing-password":
				m["MYSQL_PASSWORD"] = ""
			case "missing-broker":
				m["EXTRACTION_AMQP_URL"] = ""
			case "broker-without-password":
				m["EXTRACTION_AMQP_URL"] = "amqp://synthetic@127.0.0.1/test"
			case "broker-query":
				m["EXTRACTION_AMQP_URL"] += "?secret=synthetic-password"
			case "invalid-port":
				m["MYSQL_PORT"] = "0"
			case "reserved-queue":
				m["EXTRACTION_QUEUE"] = "amq.forbidden"
			case "unsafe-queue":
				m["EXTRACTION_QUEUE"] = "unsafe queue"
			case "relative-original":
				m["TEACHER_SOURCE_DIR"] = "relative"
			case "relative-ocr":
				m["TEACHER_OCR_EXECUTABLE"] = "relative"
			}
			c, err := LoadExtractionWorker(func(k string) string { return m[k] })
			if (name == "valid") != (err == nil) {
				t.Fatal(err)
			}
			if err != nil && strings.Contains(err.Error(), "synthetic-password") {
				t.Fatal("secret leaked")
			}
			if err == nil && c.Queue != m["EXTRACTION_QUEUE"] {
				t.Fatal("queue changed")
			}
		})
	}
}
