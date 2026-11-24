package config

import (
	"errors"
	"net/url"
	"path/filepath"
	"strings"
)

type ExtractionWorker struct {
	Database                                     Config
	BrokerURL, Queue, OriginalDir, OCRExecutable string
}

func LoadExtractionWorker(get func(string) string) (ExtractionWorker, error) {
	var c ExtractionWorker
	invalid := errors.New("invalid extraction worker configuration")
	if get("APP_ENV") != "local" && get("APP_ENV") != "test" {
		return c, invalid
	}
	for _, k := range []string{"MYSQL_HOST", "MYSQL_PORT", "MYSQL_DATABASE", "MYSQL_USER", "MYSQL_PASSWORD", "EXTRACTION_AMQP_URL", "EXTRACTION_QUEUE", "TEACHER_SOURCE_DIR", "TEACHER_OCR_EXECUTABLE"} {
		if strings.TrimSpace(get(k)) == "" {
			return c, invalid
		}
	}
	c.Database = Config{MySQLHost: get("MYSQL_HOST"), MySQLPort: get("MYSQL_PORT"), MySQLDatabase: get("MYSQL_DATABASE"), MySQLUser: get("MYSQL_USER"), MySQLPassword: get("MYSQL_PASSWORD")}
	c.BrokerURL = get("EXTRACTION_AMQP_URL")
	c.Queue = get("EXTRACTION_QUEUE")
	c.OriginalDir = get("TEACHER_SOURCE_DIR")
	c.OCRExecutable = get("TEACHER_OCR_EXECUTABLE")
	u, err := url.Parse(c.BrokerURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "amqp" && u.Scheme != "amqps") || u.RawQuery != "" || u.Fragment != "" || u.User == nil || u.User.Username() == "" || strings.HasSuffix(u.Host, ":") {
		return ExtractionWorker{}, invalid
	}
	if p, ok := u.User.Password(); !ok || p == "" {
		return ExtractionWorker{}, invalid
	}
	if u.Port() != "" && !validPort(u.Port()) {
		return ExtractionWorker{}, invalid
	}
	if !validPort(c.Database.MySQLPort) || !filepath.IsAbs(c.OriginalDir) || !filepath.IsAbs(c.OCRExecutable) || len(c.Queue) > 128 || strings.HasPrefix(c.Queue, "amq.") {
		return ExtractionWorker{}, invalid
	}
	for _, r := range c.Queue {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return ExtractionWorker{}, invalid
		}
	}
	return c, nil
}
