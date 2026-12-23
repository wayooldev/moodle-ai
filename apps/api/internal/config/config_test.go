package config

import (
	"os"
	"testing"
)

func TestLoadAPIEnvMissingEncryptionKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://moodle_ai:x@localhost:5432/moodle_ai")
	t.Setenv("CLERK_JWKS_URL", "https://example.clerk.accounts.dev/.well-known/jwks.json")
	_ = os.Unsetenv("TOKEN_ENCRYPTION_KEY")
	if _, err := LoadAPIEnv(); err == nil {
		t.Fatal("expected missing TOKEN_ENCRYPTION_KEY to fail")
	}
}

func TestLoadAPIEnvOK(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://moodle_ai:x@localhost:5432/moodle_ai")
	t.Setenv("TOKEN_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("CLERK_JWKS_URL", "https://example.clerk.accounts.dev/.well-known/jwks.json")
	env, err := LoadAPIEnv()
	if err != nil {
		t.Fatal(err)
	}
	if env.Port != 8095 {
		t.Fatalf("port = %d", env.Port)
	}
}

func TestUserAllowed(t *testing.T) {
	if !UserAllowed(nil, "user_any") {
		t.Fatal("empty allowlist must keep access open")
	}
	if !UserAllowed([]string{"user_allowed"}, "user_allowed") {
		t.Fatal("listed user must be allowed")
	}
	if UserAllowed([]string{"user_allowed"}, "user_other") {
		t.Fatal("other user must be rejected")
	}
}

func TestLoadAPIEnvAllowlist(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://moodle_ai:x@localhost:5432/moodle_ai")
	t.Setenv("TOKEN_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("CLERK_JWKS_URL", "https://example.clerk.accounts.dev/.well-known/jwks.json")
	t.Setenv("ALLOWED_CLERK_USER_IDS", "user_allowed, user_second")
	env, err := LoadAPIEnv()
	if err != nil {
		t.Fatal(err)
	}
	if len(env.AllowedClerkUserIDs) != 2 || env.AllowedClerkUserIDs[0] != "user_allowed" {
		t.Fatalf("allowlist = %v", env.AllowedClerkUserIDs)
	}
}

func TestLoadMCPEnvOK(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://moodle_ai:x@localhost:5432/moodle_ai")
	t.Setenv("TOKEN_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	t.Setenv("MCP_API_KEY", "test-key")
	env, err := LoadMCPEnv()
	if err != nil {
		t.Fatal(err)
	}
	if env.Port != 8096 {
		t.Fatalf("port = %d", env.Port)
	}
}
