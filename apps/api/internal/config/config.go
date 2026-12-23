package config

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// LoadDotEnv reads KEY=VALUE lines from the first existing file and does not override process env.
func LoadDotEnv(paths ...string) {
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			value = strings.Trim(value, `"'`)
			if key == "" {
				continue
			}
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
		_ = f.Close()
		return
	}
}

// APIEnv is the campus API process environment.
type APIEnv struct {
	DatabaseURL         string
	TokenEncryption     string
	ClerkJWKSURL        string
	AllowedClerkUserIDs []string
	Port                int
	CORSOrigins         []string
	RedisURL            string
	GeminiAPIKey        string
	GeminiModel         string
	SentryDSN           string
	LangfuseSecret      string
	LangfusePublic      string
	LangfuseBaseURL     string
}

// MCPEnv is the MCP/OAuth process environment.
type MCPEnv struct {
	DatabaseURL         string
	TokenEncryption     string
	MCPAPIKey           string
	Port                int
	PublicBaseURL       string
	WebAppURL           string
	MoodleURL           string
	MoodleToken         string
	RedisURL            string
	SentryDSN           string
	AllowedClerkUserIDs []string
}

func LoadAPIEnv() (APIEnv, error) {
	env := APIEnv{
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		TokenEncryption:     strings.TrimSpace(os.Getenv("TOKEN_ENCRYPTION_KEY")),
		ClerkJWKSURL:        strings.TrimSpace(os.Getenv("CLERK_JWKS_URL")),
		AllowedClerkUserIDs: splitCSV(os.Getenv("ALLOWED_CLERK_USER_IDS")),
		Port:                envInt("API_PORT", envInt("PORT", 8095)),
		CORSOrigins:         splitCSV(os.Getenv("CORS_ORIGINS")),
		RedisURL:            strings.TrimSpace(os.Getenv("REDIS_URL")),
		GeminiAPIKey:        strings.TrimSpace(os.Getenv("GOOGLE_GENERATIVE_AI_API_KEY")),
		GeminiModel:         strings.TrimSpace(os.Getenv("GEMINI_MODEL")),
		SentryDSN:           strings.TrimSpace(os.Getenv("SENTRY_DSN")),
		LangfuseSecret:      strings.TrimSpace(os.Getenv("LANGFUSE_SECRET_KEY")),
		LangfusePublic:      strings.TrimSpace(os.Getenv("LANGFUSE_PUBLIC_KEY")),
		LangfuseBaseURL:     strings.TrimSpace(os.Getenv("LANGFUSE_BASE_URL")),
	}
	if env.DatabaseURL == "" {
		return APIEnv{}, fmt.Errorf("DATABASE_URL is required")
	}
	if env.TokenEncryption == "" {
		return APIEnv{}, fmt.Errorf("TOKEN_ENCRYPTION_KEY is required")
	}
	if len(env.TokenEncryption) < 16 {
		return APIEnv{}, fmt.Errorf("TOKEN_ENCRYPTION_KEY is too short")
	}
	if env.ClerkJWKSURL == "" {
		return APIEnv{}, fmt.Errorf("CLERK_JWKS_URL is required")
	}
	if _, err := url.ParseRequestURI(env.ClerkJWKSURL); err != nil {
		return APIEnv{}, fmt.Errorf("CLERK_JWKS_URL is invalid")
	}
	if len(env.CORSOrigins) == 0 {
		env.CORSOrigins = []string{
			"https://moodle-ai.wayool.com",
			"http://127.0.0.1:5173",
			"http://localhost:5173",
		}
	}
	return env, nil
}

func LoadMCPEnv() (MCPEnv, error) {
	env := MCPEnv{
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		TokenEncryption:     strings.TrimSpace(os.Getenv("TOKEN_ENCRYPTION_KEY")),
		MCPAPIKey:           strings.TrimSpace(os.Getenv("MCP_API_KEY")),
		Port:                envInt("MCP_PORT", envInt("PORT", 8096)),
		PublicBaseURL:       strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/"),
		WebAppURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("WEB_APP_URL")), "/"),
		MoodleURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("MOODLE_URL")), "/"),
		MoodleToken:         strings.TrimSpace(os.Getenv("MOODLE_TOKEN")),
		RedisURL:            strings.TrimSpace(os.Getenv("REDIS_URL")),
		SentryDSN:           strings.TrimSpace(os.Getenv("SENTRY_DSN")),
		AllowedClerkUserIDs: splitCSV(os.Getenv("ALLOWED_CLERK_USER_IDS")),
	}
	if env.DatabaseURL == "" {
		return MCPEnv{}, fmt.Errorf("DATABASE_URL is required")
	}
	if env.TokenEncryption == "" {
		return MCPEnv{}, fmt.Errorf("TOKEN_ENCRYPTION_KEY is required")
	}
	if len(env.TokenEncryption) < 16 {
		return MCPEnv{}, fmt.Errorf("TOKEN_ENCRYPTION_KEY is too short")
	}
	if env.MCPAPIKey == "" {
		return MCPEnv{}, fmt.Errorf("MCP_API_KEY is required")
	}
	if env.PublicBaseURL == "" {
		env.PublicBaseURL = "http://127.0.0.1:8096"
	}
	if env.WebAppURL == "" {
		env.WebAppURL = "http://127.0.0.1:5173"
	}
	return env, nil
}

func envInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

// UserAllowed reports whether userID may use the product. An empty allowlist keeps multi-user access.
func UserAllowed(allowed []string, userID string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, id := range allowed {
		if id == userID {
			return true
		}
	}
	return false
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
