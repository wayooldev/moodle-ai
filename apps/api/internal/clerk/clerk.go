package clerk

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/wayooldev/moodle-ai/apps/api/internal/config"
)

type contextKey string

const userIDKey contextKey = "clerkUserID"

type Verifier struct {
	jwksURL string
	mu      sync.Mutex
	jwks    keyfunc.Keyfunc
	allowed []string
}

func NewVerifier(jwksURL string) *Verifier {
	return &Verifier{jwksURL: jwksURL}
}

func (v *Verifier) RestrictTo(userIDs []string) {
	v.allowed = append([]string(nil), userIDs...)
}

func (v *Verifier) ensureJWKS(ctx context.Context) (keyfunc.Keyfunc, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.jwks != nil {
		return v.jwks, nil
	}
	if v.jwksURL == "" {
		return nil, fmt.Errorf("CLERK_JWKS_URL is required")
	}
	k, err := keyfunc.NewDefaultCtx(ctx, []string{v.jwksURL})
	if err != nil {
		return nil, err
	}
	v.jwks = k
	return v.jwks, nil
}

func (v *Verifier) UserIDFromRequest(ctx context.Context, r *http.Request) (string, error) {
	authz := r.Header.Get("Authorization")
	if !strings.HasPrefix(strings.ToLower(authz), "bearer ") {
		return "", fmt.Errorf("missing bearer token")
	}
	tokenStr := strings.TrimSpace(authz[7:])
	if tokenStr == "" {
		return "", fmt.Errorf("empty bearer token")
	}
	jwks, err := v.ensureJWKS(ctx)
	if err != nil {
		return "", err
	}
	parsed, err := jwt.Parse(tokenStr, jwks.Keyfunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !parsed.Valid {
		return "", fmt.Errorf("invalid token: %w", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid claims")
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", fmt.Errorf("missing sub")
	}
	return sub, nil
}

func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(userIDKey).(string)
	return v, ok && v != ""
}

func (v *Verifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := v.UserIDFromRequest(r.Context(), r)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Unauthorized"}`))
			return
		}
		if !config.UserAllowed(v.allowed, userID) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"Esta cuenta no tiene acceso"}`))
			return
		}
		next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), userID)))
	})
}
