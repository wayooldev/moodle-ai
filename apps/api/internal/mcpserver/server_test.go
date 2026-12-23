package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/wayooldev/moodle-ai/apps/api/internal/config"
	"github.com/wayooldev/moodle-ai/apps/api/internal/db"
	"github.com/wayooldev/moodle-ai/apps/api/internal/oauth"
	"github.com/wayooldev/moodle-ai/apps/api/internal/ratelimit"
)

type fakeMCPStore struct {
	clients map[string]*db.OAuthClient
	codes   map[string]*db.AuthCode
	access  map[string]*db.AccessToken
	refresh map[string]*db.RefreshToken
	creds   map[string]*db.Credential
	issued  int
}

func newFakeMCPStore() *fakeMCPStore {
	secret := oauth.SHA256Hex("alexa-secret")
	return &fakeMCPStore{
		clients: map[string]*db.OAuthClient{
			"alexa": {ClientID: "alexa", ClientSecretHash: secret, RedirectURIs: []string{"https://example.com/cb"}},
		},
		codes:   map[string]*db.AuthCode{},
		access:  map[string]*db.AccessToken{},
		refresh: map[string]*db.RefreshToken{},
		creds:   map[string]*db.Credential{},
	}
}

func (f *fakeMCPStore) GetOAuthClient(_ context.Context, clientID string) (*db.OAuthClient, error) {
	return f.clients[clientID], nil
}
func (f *fakeMCPStore) GetAuthCode(_ context.Context, code string) (*db.AuthCode, error) {
	return f.codes[code], nil
}
func (f *fakeMCPStore) MarkAuthCodeUsed(_ context.Context, code string) error {
	if row := f.codes[code]; row != nil {
		now := time.Now()
		row.UsedAt = &now
	}
	return nil
}
func (f *fakeMCPStore) InsertAccessToken(_ context.Context, token db.AccessToken) error {
	f.access[token.TokenHash] = &token
	f.issued++
	return nil
}
func (f *fakeMCPStore) InsertRefreshToken(_ context.Context, token db.RefreshToken) error {
	f.refresh[token.TokenHash] = &token
	return nil
}
func (f *fakeMCPStore) GetAccessToken(_ context.Context, hash string) (*db.AccessToken, error) {
	return f.access[hash], nil
}
func (f *fakeMCPStore) GetRefreshToken(_ context.Context, hash string) (*db.RefreshToken, error) {
	return f.refresh[hash], nil
}
func (f *fakeMCPStore) GetCredentialByUserID(_ context.Context, userID string) (*db.Credential, error) {
	return f.creds[userID], nil
}
func (f *fakeMCPStore) ClerkUserIDByUserID(_ context.Context, userID string) (string, error) {
	return "clerk-" + userID, nil
}

func testMCP() *Server {
	return &Server{
		Env: config.MCPEnv{
			MCPAPIKey:     "test-key",
			PublicBaseURL: "https://mcp-lms.wayool.com",
			WebAppURL:     "http://127.0.0.1:5173",
			MoodleURL:     "https://moodle.example",
			MoodleToken:   "svc",
		},
		TokenRL: ratelimit.TokenLimiter(""),
		MCPRL:   ratelimit.MCPLimiter(""),
	}
}

func TestHealth(t *testing.T) {
	h := testMCP().Handler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("health %d", rec.Code)
	}
}

func TestMCPUnauthorizedNoWWWAuthenticate(t *testing.T) {
	h := testMCP().Handler()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Header().Get("WWW-Authenticate") != "" {
		t.Fatal("Alexa 401 must omit WWW-Authenticate")
	}
}

func TestMCPBearerWithoutCampusReturnsNotLinked(t *testing.T) {
	store := newFakeMCPStore()
	token := "user-access-token"
	uid := "user-1"
	store.access[oauth.SHA256Hex(token)] = &db.AccessToken{
		TokenHash: oauth.SHA256Hex(token),
		ClientID:  "alexa",
		UserID:    &uid,
		Scope:     "mcp:tools",
		ExpiresAt: time.Now().Add(time.Minute),
	}
	srv := testMCP()
	srv.Store = store
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("WWW-Authenticate") != "" {
		t.Fatal("linked-user failure must omit WWW-Authenticate")
	}
	if !strings.Contains(rec.Body.String(), "moodle_not_linked") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestAuthorizeRedirect(t *testing.T) {
	h := testMCP().Handler()
	req := httptest.NewRequest(http.MethodGet, "/oauth/authorize?client_id=alexa&redirect_uri=https://example.com/cb&code_challenge=abc&code_challenge_method=S256", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 302 {
		t.Fatalf("status %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if !strings.Contains(loc, "/oauth/alexa/consent") {
		t.Fatalf("location %s", loc)
	}
}

func TestTokenRateLimitFailClosed(t *testing.T) {
	l := ratelimit.New("token", 1, 60, ratelimit.FailClosed, "redis://127.0.0.1:1/0")
	if l.Limit(nil, "client:alexa").Success {
		t.Fatal("token limiter must fail closed when redis is down")
	}
}

func TestTokenPKCEAndInvalidVerifier(t *testing.T) {
	store := newFakeMCPStore()
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	store.codes["good-code"] = &db.AuthCode{
		Code:          "good-code",
		ClientID:      "alexa",
		UserID:        "user-1",
		RedirectURI:   "https://example.com/cb",
		CodeChallenge: "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM",
		Scope:         "mcp:tools",
		ExpiresAt:     time.Now().Add(time.Minute),
	}
	store.codes["bad-code"] = &db.AuthCode{
		Code:          "bad-code",
		ClientID:      "alexa",
		UserID:        "user-1",
		RedirectURI:   "https://example.com/cb",
		CodeChallenge: "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM",
		Scope:         "mcp:tools",
		ExpiresAt:     time.Now().Add(time.Minute),
	}
	srv := testMCP()
	srv.Store = store
	h := srv.Handler()

	okBody := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {"alexa"},
		"client_secret": {"alexa-secret"},
		"code":          {"good-code"},
		"redirect_uri":  {"https://example.com/cb"},
		"code_verifier": {verifier},
	}
	okReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(okBody.Encode()))
	okReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	okRec := httptest.NewRecorder()
	h.ServeHTTP(okRec, okReq)
	if okRec.Code != 200 {
		t.Fatalf("valid exchange %d %s", okRec.Code, okRec.Body.String())
	}
	var payload map[string]any
	_ = json.Unmarshal(okRec.Body.Bytes(), &payload)
	if payload["access_token"] == nil {
		t.Fatal("expected access_token")
	}

	badBody := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {"alexa"},
		"client_secret": {"alexa-secret"},
		"code":          {"bad-code"},
		"redirect_uri":  {"https://example.com/cb"},
		"code_verifier": {"wrong-verifier-value-wrong-verifier-value-xxxx"},
	}
	badReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(badBody.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != 400 {
		t.Fatalf("invalid verifier %d %s", badRec.Code, badRec.Body.String())
	}
}

func TestTokenHTTP429FailClosed(t *testing.T) {
	store := newFakeMCPStore()
	srv := testMCP()
	srv.Store = store
	srv.TokenRL = ratelimit.New("token", 1, time.Minute, ratelimit.FailClosed, "redis://127.0.0.1:1/0")
	h := srv.Handler()
	body := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {"alexa"},
		"client_secret": {"alexa-secret"},
	}
	req := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(body.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 429 {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if store.issued != 0 {
		t.Fatal("must not issue token when limiter fails closed")
	}
}

func TestMCPInitializeAndGetSiteInfo(t *testing.T) {
	moodle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("wsfunction") != "core_webservice_get_site_info" {
			t.Errorf("unexpected wsfunction %s", r.Form.Get("wsfunction"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sitename":"Demo Campus","username":"svc","userid":7}`))
	}))
	defer moodle.Close()

	srv := testMCP()
	srv.Env.MoodleURL = moodle.URL
	srv.Env.MoodleToken = "svc-token"
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()

	initBody := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0.0.1"}}}`
	initReq, _ := http.NewRequest(http.MethodPost, httpSrv.URL+"/mcp", strings.NewReader(initBody))
	initReq.Header.Set("Content-Type", "application/json")
	initReq.Header.Set("Accept", "application/json, text/event-stream")
	initReq.Header.Set("X-Api-Key", "test-key")
	initRes, err := http.DefaultClient.Do(initReq)
	if err != nil {
		t.Fatal(err)
	}
	initRaw, _ := io.ReadAll(initRes.Body)
	_ = initRes.Body.Close()
	if initRes.StatusCode != 200 {
		t.Fatalf("initialize status %d body %s", initRes.StatusCode, initRaw)
	}
	session := initRes.Header.Get("Mcp-Session-Id")

	callBody := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_site_info","arguments":{}}}`
	callReq, _ := http.NewRequest(http.MethodPost, httpSrv.URL+"/mcp", bytes.NewReader([]byte(callBody)))
	callReq.Header.Set("Content-Type", "application/json")
	callReq.Header.Set("Accept", "application/json, text/event-stream")
	callReq.Header.Set("X-Api-Key", "test-key")
	if session != "" {
		callReq.Header.Set("Mcp-Session-Id", session)
	}
	callRes, err := http.DefaultClient.Do(callReq)
	if err != nil {
		t.Fatal(err)
	}
	callRaw, _ := io.ReadAll(callRes.Body)
	_ = callRes.Body.Close()
	if callRes.StatusCode != 200 {
		t.Fatalf("tools/call status %d body %s", callRes.StatusCode, callRaw)
	}
	if !strings.Contains(string(callRaw), "Demo Campus") {
		t.Fatalf("expected site info in %s", callRaw)
	}
}
