package config

import (
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	TeacherAsyncEnabled                                                                                 bool
	TeacherOCRScaleDivisor                                                                              int
	TeacherSourceDir, TeacherOCRExecutable                                                              string
	Version, HTTPAddr, MySQLHost, MySQLPort, MySQLDatabase, MySQLUser, MySQLPassword, QdrantURL, AppEnv string
	SyntheticAuthEnabled                                                                                bool
	AccountAuthEnabled                                                                                  bool
	EmbeddingEnabled, EmbeddingPrivateTextEnabled                                                       bool
	EmbeddingBaseURL, EmbeddingModel, EmbeddingAPIKey                                                   string
	EmbeddingDimension, EmbeddingTimeoutSeconds, EmbeddingMaxRetries, EmbeddingDailyTokenBudget         int
	ChatEnabled                                                                                         bool
	ChatBaseURL, ChatModel, ChatAPIKey                                                                  string
	ChatTimeoutSeconds, ChatMaxTokens                                                                   int
	MCPAuthToken, MCPTokenKey                                                                           string
}

func Load(get func(string) string) (Config, error) {
	keys := []string{"APP_VERSION", "HTTP_ADDR", "MYSQL_HOST", "MYSQL_PORT", "MYSQL_DATABASE", "MYSQL_USER", "MYSQL_PASSWORD", "QDRANT_URL"}
	for _, k := range keys {
		if strings.TrimSpace(get(k)) == "" {
			return Config{}, fmt.Errorf("invalid configuration: %s", k)
		}
	}
	c := Config{Version: get(keys[0]), HTTPAddr: get(keys[1]), MySQLHost: get(keys[2]), MySQLPort: get(keys[3]), MySQLDatabase: get(keys[4]), MySQLUser: get(keys[5]), MySQLPassword: get(keys[6]), QdrantURL: get(keys[7]), AppEnv: get("APP_ENV")}
	if err := loadEmbeddingConfig(&c, get); err != nil {
		return Config{}, err
	}
	if err := loadChatConfig(&c, get); err != nil {
		return Config{}, err
	}
	c.MCPAuthToken = strings.TrimSpace(get("MCP_AUTH_TOKEN"))
	c.MCPTokenKey = strings.TrimSpace(get("MCP_TOKEN_KEY"))
	if c.MCPTokenKey != "" && len(c.MCPTokenKey) != 32 && len(c.MCPTokenKey) != 64 {
		return Config{}, fmt.Errorf("invalid configuration: MCP_TOKEN_KEY")
	}
	flag := strings.ToLower(strings.TrimSpace(get("SYNTHETIC_AUTH_ENABLED")))
	if flag != "" && flag != "true" && flag != "false" {
		return Config{}, fmt.Errorf("invalid configuration: SYNTHETIC_AUTH_ENABLED")
	}
	c.SyntheticAuthEnabled = flag == "true"
	if c.SyntheticAuthEnabled && c.AppEnv != "local" && c.AppEnv != "test" {
		return Config{}, fmt.Errorf("invalid configuration: SYNTHETIC_AUTH_ENABLED")
	}
	accountFlag := strings.ToLower(strings.TrimSpace(get("ACCOUNT_AUTH_ENABLED")))
	if accountFlag != "" && accountFlag != "true" && accountFlag != "false" {
		return Config{}, fmt.Errorf("invalid configuration: ACCOUNT_AUTH_ENABLED")
	}
	c.AccountAuthEnabled = accountFlag == "true"
	c.TeacherSourceDir = get("TEACHER_SOURCE_DIR")
	c.TeacherOCRExecutable = get("TEACHER_OCR_EXECUTABLE")
	c.TeacherOCRScaleDivisor = 1
	if value := get("TEACHER_OCR_SCALE_DIVISOR"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 4 || c.TeacherOCRExecutable == "" {
			return Config{}, fmt.Errorf("invalid configuration: TEACHER_OCR_SCALE_DIVISOR")
		}
		c.TeacherOCRScaleDivisor = n
	}
	if c.TeacherSourceDir != "" || c.TeacherOCRExecutable != "" {
		if !c.AccountAuthEnabled || !filepath.IsAbs(c.TeacherSourceDir) || !filepath.IsAbs(c.TeacherOCRExecutable) {
			return Config{}, fmt.Errorf("invalid configuration: teacher upload")
		}
	}
	asyncFlag := strings.ToLower(strings.TrimSpace(get("TEACHER_ASYNC_ENABLED")))
	if asyncFlag != "" && asyncFlag != "true" && asyncFlag != "false" {
		return Config{}, fmt.Errorf("invalid configuration: TEACHER_ASYNC_ENABLED")
	}
	c.TeacherAsyncEnabled = asyncFlag == "true"
	if c.TeacherAsyncEnabled && (!c.AccountAuthEnabled || c.TeacherSourceDir == "" || c.TeacherOCRExecutable == "") {
		return Config{}, fmt.Errorf("invalid configuration: TEACHER_ASYNC_ENABLED")
	}
	if c.AccountAuthEnabled && c.AppEnv != "local" && c.AppEnv != "test" {
		return Config{}, fmt.Errorf("invalid configuration: ACCOUNT_AUTH_ENABLED")
	}
	if c.AccountAuthEnabled && c.SyntheticAuthEnabled {
		return Config{}, fmt.Errorf("invalid configuration: authentication modes are mutually exclusive")
	}
	if len(c.Version) > 64 || strings.ContainsAny(c.Version, "\r\n") {
		return Config{}, fmt.Errorf("invalid configuration: APP_VERSION")
	}
	_, port, e := net.SplitHostPort(c.HTTPAddr)
	if e != nil || !validPort(port) {
		return Config{}, fmt.Errorf("invalid configuration: HTTP_ADDR")
	}
	if !validPort(c.MySQLPort) {
		return Config{}, fmt.Errorf("invalid configuration: MYSQL_PORT")
	}
	u, e := url.Parse(c.QdrantURL)
	if e != nil || u.Hostname() == "" || (u.Port() != "" && !validPort(u.Port())) || strings.HasSuffix(u.Host, ":") || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return Config{}, fmt.Errorf("invalid configuration: QDRANT_URL")
	}
	return c, nil
}

func loadEmbeddingConfig(c *Config, get func(string) string) error {
	keys := []string{"EMBEDDING_BASE_URL", "EMBEDDING_MODEL", "EMBEDDING_DIM", "EMBEDDING_API_KEY", "EMBEDDING_TIMEOUT_SECONDS", "EMBEDDING_MAX_RETRIES", "EMBEDDING_DAILY_TOKEN_BUDGET"}
	configured := false
	for _, key := range keys {
		if strings.TrimSpace(get(key)) != "" {
			configured = true
		}
	}
	privateText := strings.ToLower(strings.TrimSpace(get("EMBEDDING_PRIVATE_TEXT_ENABLED")))
	if privateText != "" && privateText != "true" && privateText != "false" {
		return fmt.Errorf("invalid configuration: EMBEDDING_PRIVATE_TEXT_ENABLED")
	}
	c.EmbeddingPrivateTextEnabled = privateText == "true"
	if !configured {
		if c.EmbeddingPrivateTextEnabled {
			return fmt.Errorf("invalid configuration: EMBEDDING_PRIVATE_TEXT_ENABLED requires embedding configuration")
		}
		return nil
	}
	for _, key := range keys {
		if strings.TrimSpace(get(key)) == "" {
			return fmt.Errorf("invalid configuration: %s", key)
		}
	}
	u, err := url.Parse(get("EMBEDDING_BASE_URL"))
	localBase := strings.ToLower(strings.TrimSpace(get("EMBEDDING_LOCAL_BASE_URL"))) == "true"
	if localBase && (c.AppEnv != "local" && c.AppEnv != "test") {
		return fmt.Errorf("invalid configuration: EMBEDDING_LOCAL_BASE_URL")
	}
	if localBase {
		// Local/test only: an in-process stand-in gateway for automated verification.
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("invalid configuration: EMBEDDING_BASE_URL")
		}
	} else if err != nil || u.Scheme != "https" || u.Hostname() != "ai-gateway.devops.hello1023.com" || (u.Port() != "" && u.Port() != "443") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "/v1" || strings.HasSuffix(u.Host, ":") {
		return fmt.Errorf("invalid configuration: EMBEDDING_BASE_URL")
	}
	if get("EMBEDDING_MODEL") != "course-embedding" || strings.ContainsAny(get("EMBEDDING_MODEL"), "\r\n") {
		return fmt.Errorf("invalid configuration: EMBEDDING_MODEL")
	}
	c.EmbeddingBaseURL = strings.TrimRight(get("EMBEDDING_BASE_URL"), "/")
	c.EmbeddingModel = get("EMBEDDING_MODEL")
	c.EmbeddingAPIKey = get("EMBEDDING_API_KEY")
	for _, char := range c.EmbeddingAPIKey {
		if char < 0x21 || char > 0x7e {
			return fmt.Errorf("invalid configuration: EMBEDDING_API_KEY")
		}
	}
	for _, field := range []struct {
		key string
		dst *int
		min int
		max int
	}{{"EMBEDDING_DIM", &c.EmbeddingDimension, 2048, 2048}, {"EMBEDDING_TIMEOUT_SECONDS", &c.EmbeddingTimeoutSeconds, 1, 60}, {"EMBEDDING_MAX_RETRIES", &c.EmbeddingMaxRetries, 0, 2}, {"EMBEDDING_DAILY_TOKEN_BUDGET", &c.EmbeddingDailyTokenBudget, 1, 20000000}} {
		n, parseErr := strconv.Atoi(get(field.key))
		if parseErr != nil || n < field.min || n > field.max {
			return fmt.Errorf("invalid configuration: %s", field.key)
		}
		*field.dst = n
	}
	c.EmbeddingEnabled = true
	return nil
}

func validPort(s string) bool { n, e := strconv.Atoi(s); return e == nil && n > 0 && n <= 65535 }

// loadChatConfig keeps the chat model optional: without it the assistant
// endpoints degrade to an explicit unavailable answer instead of guessing.
func loadChatConfig(c *Config, get func(string) string) error {
	keys := []string{"CHAT_BASE_URL", "CHAT_MODEL", "CHAT_API_KEY"}
	configured := false
	for _, key := range keys {
		if strings.TrimSpace(get(key)) != "" {
			configured = true
		}
	}
	c.ChatTimeoutSeconds = 60
	c.ChatMaxTokens = 1024
	if !configured {
		return nil
	}
	for _, key := range keys {
		if strings.TrimSpace(get(key)) == "" {
			return fmt.Errorf("invalid configuration: %s", key)
		}
	}
	if !strings.HasPrefix(get("CHAT_BASE_URL"), "https://") && get("APP_ENV") != "local" && get("APP_ENV") != "test" {
		return fmt.Errorf("invalid configuration: CHAT_BASE_URL")
	}
	if strings.ContainsAny(get("CHAT_BASE_URL")+get("CHAT_MODEL"), "\r\n") {
		return fmt.Errorf("invalid configuration: CHAT_BASE_URL")
	}
	c.ChatBaseURL = strings.TrimRight(get("CHAT_BASE_URL"), "/")
	c.ChatModel = get("CHAT_MODEL")
	c.ChatAPIKey = get("CHAT_API_KEY")
	for _, char := range c.ChatAPIKey {
		if char < 0x21 || char > 0x7e {
			return fmt.Errorf("invalid configuration: CHAT_API_KEY")
		}
	}
	for _, field := range []struct {
		key string
		dst *int
		min int
		max int
	}{{"CHAT_TIMEOUT_SECONDS", &c.ChatTimeoutSeconds, 5, 120}, {"CHAT_MAX_TOKENS", &c.ChatMaxTokens, 64, 4096}} {
		raw := strings.TrimSpace(get(field.key))
		if raw == "" {
			continue
		}
		n, parseErr := strconv.Atoi(raw)
		if parseErr != nil || n < field.min || n > field.max {
			return fmt.Errorf("invalid configuration: %s", field.key)
		}
		*field.dst = n
	}
	c.ChatEnabled = true
	return nil
}
