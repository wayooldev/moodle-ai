package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAPIProcessRefusesListenWithoutEncryptionKey(t *testing.T) {
	if os.Getenv("SKIP_BOOT_TEST") == "1" {
		t.Skip("boot test skipped")
	}
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	cmd := exec.Command("go", "run", "./cmd/api")
	cmd.Dir = root
	cmd.Env = append(os.Environ(),
		"DATABASE_URL=postgres://moodle_ai:x@127.0.0.1:5432/moodle_ai",
		"CLERK_JWKS_URL=https://example.clerk.accounts.dev/.well-known/jwks.json",
		"TOKEN_ENCRYPTION_KEY=",
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected boot failure, output=%s", out)
	}
}
