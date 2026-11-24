package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func good() map[string]string {
	return map[string]string{"APP_VERSION": "test", "HTTP_ADDR": ":8080", "MYSQL_HOST": "mysql", "MYSQL_PORT": "3306", "MYSQL_DATABASE": "test", "MYSQL_USER": "test", "MYSQL_PASSWORD": "test-only-password", "QDRANT_URL": "http://qdrant:6333"}
}

func TestTeacherUploadConfigBoundary(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		root, exe, auth, env string
		wantErr              bool
	}{
		{root, filepath.Join(root, "ocr"), "true", "test", false},
		{root, "", "true", "test", true},
		{"", filepath.Join(root, "ocr"), "true", "test", true},
		{root, "tesseract", "true", "test", true},
		{root, filepath.Join(root, "ocr"), "false", "test", true},
		{root, filepath.Join(root, "ocr"), "true", "production", true},
	} {
		m := good()
		m["TEACHER_SOURCE_DIR"], m["TEACHER_OCR_EXECUTABLE"], m["ACCOUNT_AUTH_ENABLED"], m["APP_ENV"] = tc.root, tc.exe, tc.auth, tc.env
		_, err := Load(func(k string) string { return m[k] })
		if (err != nil) != tc.wantErr {
			t.Errorf("config gate: err=%v wantErr=%t", err, tc.wantErr)
		}
	}
}

func TestTeacherOCRScaleConfigBoundary(t *testing.T) {
	root := t.TempDir()
	for _, value := range []string{"0", "5", "bad", "2"} {
		m := good()
		m["APP_ENV"] = "test"
		m["ACCOUNT_AUTH_ENABLED"] = "true"
		m["TEACHER_SOURCE_DIR"] = root
		m["TEACHER_OCR_EXECUTABLE"] = filepath.Join(root, "ocr")
		m["TEACHER_OCR_SCALE_DIVISOR"] = value
		c, err := Load(func(k string) string { return m[k] })
		if value == "2" {
			if err != nil || c.TeacherOCRScaleDivisor != 2 {
				t.Fatal("valid scaling rejected")
			}
		} else if err == nil {
			t.Fatal("invalid scaling accepted")
		}
	}
}
func TestNormalConfig(t *testing.T) {
	m := good()
	c, e := Load(func(k string) string { return m[k] })
	if e != nil {
		t.Fatal(e)
	}
	if c.EmbeddingEnabled || c.EmbeddingPrivateTextEnabled {
		t.Fatal("embedding must remain disabled when gateway settings are absent")
	}
}

func embeddingConfig(m map[string]string) {
	m["EMBEDDING_BASE_URL"] = "https://ai-gateway.devops.hello1023.com/v1"
	m["EMBEDDING_MODEL"] = "course-embedding"
	m["EMBEDDING_DIM"] = "2048"
	m["EMBEDDING_API_KEY"] = "synthetic-test-key"
	m["EMBEDDING_TIMEOUT_SECONDS"] = "15"
	m["EMBEDDING_MAX_RETRIES"] = "1"
	m["EMBEDDING_DAILY_TOKEN_BUDGET"] = "200000"
}

func TestEmbeddingConfigIsOptInAndValidated(t *testing.T) {
	m := good()
	embeddingConfig(m)
	c, err := Load(func(k string) string { return m[k] })
	if err != nil {
		t.Fatal(err)
	}
	if !c.EmbeddingEnabled || c.EmbeddingPrivateTextEnabled || c.EmbeddingDimension != 2048 || c.EmbeddingDailyTokenBudget != 200000 {
		t.Fatalf("unexpected gateway config: %+v", c)
	}
	for _, tc := range []struct{ key, value string }{
		{"EMBEDDING_BASE_URL", "http://ai-gateway.devops.hello1023.com/v1"},
		{"EMBEDDING_BASE_URL", "https://user:secret@example.com/v1"},
		{"EMBEDDING_BASE_URL", "https://example.com/v1"},
		{"EMBEDDING_BASE_URL", "https://ai-gateway.devops.hello1023.com/other"},
		{"EMBEDDING_DIM", "1536"},
		{"EMBEDDING_MODEL", "other-model"},
		{"EMBEDDING_TIMEOUT_SECONDS", "0"},
		{"EMBEDDING_MAX_RETRIES", "3"},
		{"EMBEDDING_DAILY_TOKEN_BUDGET", "0"},
		{"EMBEDDING_MODEL", "bad\nmodel"},
		{"EMBEDDING_API_KEY", "bad\nkey"},
	} {
		m := good()
		embeddingConfig(m)
		m[tc.key] = tc.value
		_, err := Load(func(k string) string { return m[k] })
		if err == nil || strings.Contains(err.Error(), "synthetic-test-key") {
			t.Errorf("invalid %s accepted or secret leaked: %v", tc.key, err)
		}
	}
}

func TestEmbeddingConfigRequiresCompleteSettings(t *testing.T) {
	m := good()
	embeddingConfig(m)
	delete(m, "EMBEDDING_API_KEY")
	_, err := Load(func(k string) string { return m[k] })
	if err == nil || !strings.Contains(err.Error(), "EMBEDDING_API_KEY") {
		t.Fatalf("partial gateway config was not rejected: %v", err)
	}
	m = good()
	m["EMBEDDING_PRIVATE_TEXT_ENABLED"] = "true"
	if _, err := Load(func(k string) string { return m[k] }); err == nil {
		t.Fatal("private-text opt-in without gateway config was accepted")
	}
}
func TestSyntheticAuthEnvironmentGate(t *testing.T) {
	for _, tc := range []struct {
		env, enabled string
		wantErr      bool
	}{{"local", "true", false}, {"test", "true", false}, {"production", "true", true}, {"", "true", true}, {"local", "false", false}} {
		m := good()
		m["APP_ENV"] = tc.env
		m["SYNTHETIC_AUTH_ENABLED"] = tc.enabled
		_, err := Load(func(k string) string { return m[k] })
		if (err != nil) != tc.wantErr {
			t.Errorf("APP_ENV=%q enabled=%q err=%v", tc.env, tc.enabled, err)
		}
	}
}
func TestAccountAuthEnvironmentGate(t *testing.T) {
	for _, tc := range []struct {
		env, account, synthetic string
		wantErr                 bool
	}{{"local", "true", "false", false}, {"test", "true", "false", false}, {"production", "true", "false", true}, {"local", "true", "true", true}, {"local", "invalid", "false", true}, {"local", "false", "true", false}} {
		m := good()
		m["APP_ENV"], m["ACCOUNT_AUTH_ENABLED"], m["SYNTHETIC_AUTH_ENABLED"] = tc.env, tc.account, tc.synthetic
		_, err := Load(func(k string) string { return m[k] })
		if (err != nil) != tc.wantErr {
			t.Errorf("APP_ENV=%q account=%q synthetic=%q err=%v", tc.env, tc.account, tc.synthetic, err)
		}
	}
}
func TestFailureMissingEveryKey(t *testing.T) {
	for key := range good() {
		t.Run(key, func(t *testing.T) {
			m := good()
			delete(m, key)
			_, e := Load(func(k string) string { return m[k] })
			if e == nil || !strings.Contains(e.Error(), key) {
				t.Fatal("missing key accepted")
			}
			if strings.Contains(e.Error(), m["MYSQL_PASSWORD"]) && m["MYSQL_PASSWORD"] != "" {
				t.Fatal("secret leaked")
			}
		})
	}
}
func TestBoundaryInvalidConfig(t *testing.T) {
	for _, v := range []struct{ k, v string }{{"QDRANT_URL", "http://qdrant:0"}, {"QDRANT_URL", "http://qdrant:65536"}, {"QDRANT_URL", "http://qdrant:"}, {"MYSQL_PORT", "0"}, {"MYSQL_PORT", "65536"}, {"HTTP_ADDR", ":abc"}, {"QDRANT_URL", "file:///secret"}, {"QDRANT_URL", "http://u:secret@host"}, {"QDRANT_URL", "http://host?secret=x"}, {"QDRANT_URL", "http://host#fragment"}, {"APP_VERSION", strings.Repeat("a", 65)}} {
		m := good()
		m[v.k] = v.v
		if _, e := Load(func(k string) string { return m[k] }); e == nil {
			t.Errorf("accepted invalid %s", v.k)
		}
	}
}
