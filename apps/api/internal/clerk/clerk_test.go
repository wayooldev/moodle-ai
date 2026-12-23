package clerk

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddlewareUnauthorizedWithoutBearer(t *testing.T) {
	v := NewVerifier("https://example.invalid/.well-known/jwks.json")
	h := v.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/moodle/status", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
