package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wayooldev/moodle-ai/apps/api/internal/config"
	"github.com/wayooldev/moodle-ai/apps/api/internal/crypto"
	"github.com/wayooldev/moodle-ai/apps/api/internal/db"
	"github.com/wayooldev/moodle-ai/apps/api/internal/httpserver"
	"github.com/wayooldev/moodle-ai/apps/api/internal/moodle"
	"github.com/wayooldev/moodle-ai/apps/api/internal/oauth"
	"github.com/wayooldev/moodle-ai/apps/api/internal/ratelimit"
)

type MCPStore interface {
	GetOAuthClient(ctx context.Context, clientID string) (*db.OAuthClient, error)
	GetAuthCode(ctx context.Context, code string) (*db.AuthCode, error)
	MarkAuthCodeUsed(ctx context.Context, code string) error
	InsertAccessToken(ctx context.Context, token db.AccessToken) error
	InsertRefreshToken(ctx context.Context, token db.RefreshToken) error
	GetAccessToken(ctx context.Context, hash string) (*db.AccessToken, error)
	GetRefreshToken(ctx context.Context, hash string) (*db.RefreshToken, error)
	GetCredentialByUserID(ctx context.Context, userID string) (*db.Credential, error)
	ClerkUserIDByUserID(ctx context.Context, userID string) (string, error)
}

type Server struct {
	Env     config.MCPEnv
	Store   MCPStore
	TokenRL *ratelimit.Limiter
	MCPRL   *ratelimit.Limiter
}

func New(env config.MCPEnv, store *db.Store) *Server {
	return &Server{
		Env:     env,
		Store:   store,
		TokenRL: ratelimit.TokenLimiter(env.RedisURL),
		MCPRL:   ratelimit.MCPLimiter(env.RedisURL),
	}
}

func (s *Server) resourceURI() string {
	return s.Env.PublicBaseURL + "/mcp"
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/.well-known/oauth-authorization-server", s.asMetadata)
	mux.HandleFunc("/.well-known/oauth-protected-resource", s.prMetadata)
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", s.prMetadata)
	mux.HandleFunc("/oauth/authorize", s.authorize)
	mux.HandleFunc("/oauth/token", s.token)
	mux.HandleFunc("/register", s.notFound)

	streamable := mcp.NewStreamableHTTPHandler(s.mcpServerForRequest, nil)
	sse := mcp.NewSSEHandler(s.mcpServerForRequest, nil)
	mux.Handle("/mcp", s.withMCPAuth(streamable))
	mux.Handle("/sse", s.withMCPAuth(sse))
	mux.Handle("/messages", s.withMCPAuth(sse))
	return httpserver.Recover(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, 200, map[string]any{
		"status":     "ok",
		"service":    "moodle-ai-mcp",
		"transports": []string{"streamable-http:/mcp", "legacy-sse:/sse"},
		"oauth":      true,
	})
}

func (s *Server) notFound(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, 404, map[string]any{"error": "Not found"})
}

func (s *Server) asMetadata(w http.ResponseWriter, _ *http.Request) {
	issuer := s.Env.PublicBaseURL
	httpserver.WriteJSON(w, 200, map[string]any{
		"issuer":                                issuer,
		"authorization_endpoint":                issuer + "/oauth/authorize",
		"token_endpoint":                        issuer + "/oauth/token",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"client_credentials", "authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"scopes_supported":                      []string{"mcp:service", "mcp:tools", "mcp:resources"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post"},
	})
}

func (s *Server) prMetadata(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, 200, map[string]any{
		"resource":                 s.resourceURI(),
		"authorization_servers":    []string{s.Env.PublicBaseURL},
		"scopes_supported":         []string{"mcp:service", "mcp:tools", "mcp:resources"},
		"bearer_methods_supported": []string{"header"},
	})
}

func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	q := url.Values{}
	for _, key := range []string{"response_type", "client_id", "redirect_uri", "scope", "state", "code_challenge", "code_challenge_method", "resource"} {
		if v := r.URL.Query().Get(key); v != "" {
			q.Set(key, v)
		}
	}
	http.Redirect(w, r, s.Env.WebAppURL+"/oauth/alexa/consent?"+q.Encode(), http.StatusFound)
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpserver.WriteJSON(w, 405, map[string]any{"error": "method not allowed"})
		return
	}
	body := parseTokenBody(r)
	clientID, clientSecret := clientCreds(r, body)
	if clientID == "" || clientSecret == "" {
		httpserver.WriteJSON(w, 401, map[string]any{"error": "invalid_client"})
		return
	}
	client, err := s.Store.GetOAuthClient(r.Context(), clientID)
	if err != nil || client == nil || oauth.SHA256Hex(clientSecret) != client.ClientSecretHash {
		httpserver.WriteJSON(w, 401, map[string]any{"error": "invalid_client"})
		return
	}
	if res := s.TokenRL.Limit(r.Context(), ratelimit.Key("", client.ClientID, httpserver.ClientIP(r))); !res.Success {
		httpserver.WriteJSON(w, 429, map[string]any{"error": "too_many_requests"})
		return
	}

	switch body["grant_type"] {
	case "client_credentials":
		scope := body["scope"]
		if scope == "" {
			scope = "mcp:service"
		}
		for _, part := range strings.Fields(scope) {
			if part != "mcp:service" {
				httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_scope"})
				return
			}
		}
		resource := body["resource"]
		if resource == "" {
			resource = s.resourceURI()
		}
		if resource != s.resourceURI() {
			httpserver.WriteJSON(w, 403, map[string]any{"error": "access_denied"})
			return
		}
		access, expiresIn, err := s.issueAccess(r.Context(), client.ClientID, nil, "mcp:service", resource, "client_credentials", 3600)
		if err != nil {
			httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
			return
		}
		httpserver.WriteJSON(w, 200, map[string]any{
			"access_token": access,
			"token_type":   "Bearer",
			"expires_in":   expiresIn,
			"scope":        "mcp:service",
		})
	case "authorization_code":
		code := body["code"]
		redirect := body["redirect_uri"]
		verifier := body["code_verifier"]
		if code == "" || redirect == "" || verifier == "" {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_request"})
			return
		}
		row, err := s.Store.GetAuthCode(r.Context(), code)
		if err != nil || row == nil || row.UsedAt != nil || row.ExpiresAt.Before(time.Now()) {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_grant"})
			return
		}
		if row.ClientID != client.ClientID || row.RedirectURI != redirect || !oauth.VerifyPKCES256(verifier, row.CodeChallenge) {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_grant"})
			return
		}
		expected := s.resourceURI()
		if row.Resource != nil && *row.Resource != "" {
			expected = *row.Resource
		}
		if body["resource"] != "" && body["resource"] != expected {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_grant"})
			return
		}
		if err := s.Store.MarkAuthCodeUsed(r.Context(), code); err != nil {
			httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
			return
		}
		uid := row.UserID
		access, expiresIn, err := s.issueAccess(r.Context(), client.ClientID, &uid, row.Scope, expected, "authorization_code", 3600)
		if err != nil {
			httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
			return
		}
		refresh, err := s.issueRefresh(r.Context(), client.ClientID, row.UserID, row.Scope, expected)
		if err != nil {
			httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
			return
		}
		httpserver.WriteJSON(w, 200, map[string]any{
			"access_token":  access,
			"token_type":    "Bearer",
			"expires_in":    expiresIn,
			"refresh_token": refresh,
			"scope":         row.Scope,
		})
	case "refresh_token":
		refresh := body["refresh_token"]
		if refresh == "" {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_request"})
			return
		}
		row, err := s.Store.GetRefreshToken(r.Context(), oauth.SHA256Hex(refresh))
		if err != nil || row == nil || row.RevokedAt != nil || row.ClientID != client.ClientID || row.ExpiresAt.Before(time.Now()) {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_grant"})
			return
		}
		expected := s.resourceURI()
		if row.Resource != nil && *row.Resource != "" {
			expected = *row.Resource
		}
		if body["resource"] != "" && body["resource"] != expected {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_grant"})
			return
		}
		uid := row.UserID
		access, expiresIn, err := s.issueAccess(r.Context(), client.ClientID, &uid, row.Scope, expected, "refresh_token", 3600)
		if err != nil {
			httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
			return
		}
		httpserver.WriteJSON(w, 200, map[string]any{
			"access_token": access,
			"token_type":   "Bearer",
			"expires_in":   expiresIn,
			"scope":        row.Scope,
		})
	default:
		httpserver.WriteJSON(w, 400, map[string]any{"error": "unsupported_grant_type"})
	}
}

func (s *Server) issueAccess(ctx context.Context, clientID string, userID *string, scope, resource, grant string, expiresIn int) (string, int, error) {
	token, err := oauth.RandomToken(32)
	if err != nil {
		return "", 0, err
	}
	err = s.Store.InsertAccessToken(ctx, db.AccessToken{
		TokenHash: oauth.SHA256Hex(token),
		ClientID:  clientID,
		UserID:    userID,
		Scope:     scope,
		Resource:  &resource,
		GrantType: grant,
		ExpiresAt: time.Now().Add(time.Duration(expiresIn) * time.Second),
	})
	return token, expiresIn, err
}

func (s *Server) issueRefresh(ctx context.Context, clientID, userID, scope, resource string) (string, error) {
	token, err := oauth.RandomToken(32)
	if err != nil {
		return "", err
	}
	err = s.Store.InsertRefreshToken(ctx, db.RefreshToken{
		TokenHash: oauth.SHA256Hex(token),
		ClientID:  clientID,
		UserID:    userID,
		Scope:     scope,
		Resource:  &resource,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	})
	return token, err
}

type mcpAuthKey struct{}

type mcpAuth struct {
	client *moodle.Client
	userID string
	status int
	body   map[string]any
}

func (s *Server) withMCPAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := s.authenticateMCP(r)
		if auth.client == nil {
			// Alexa-facing 401 MUST NOT include WWW-Authenticate.
			status := auth.status
			if status == 0 {
				status = 401
			}
			body := auth.body
			if body == nil {
				body = map[string]any{"error": "Unauthorized"}
			}
			httpserver.WriteJSON(w, status, body)
			return
		}
		if res := s.MCPRL.Limit(r.Context(), ratelimit.Key(auth.userID, "", httpserver.ClientIP(r))); !res.Success {
			httpserver.WriteJSON(w, 429, map[string]any{"error": "Too many requests"})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), mcpAuthKey{}, auth.client)))
	})
}

func unauthorizedMCP() mcpAuth {
	return mcpAuth{status: 401, body: map[string]any{"error": "Unauthorized"}}
}

func (s *Server) authenticateMCP(r *http.Request) mcpAuth {
	apiKey := r.Header.Get("X-Api-Key")
	if apiKey == "" {
		apiKey = r.URL.Query().Get("api_key")
	}
	if apiKey != "" && s.Env.MCPAPIKey != "" && apiKey == s.Env.MCPAPIKey {
		if s.Env.MoodleURL == "" || s.Env.MoodleToken == "" {
			return unauthorizedMCP()
		}
		return mcpAuth{client: moodle.NewClient(s.Env.MoodleURL, s.Env.MoodleToken)}
	}
	authz := r.Header.Get("Authorization")
	if strings.HasPrefix(authz, "Bearer ") {
		if s.Store == nil {
			return unauthorizedMCP()
		}
		token := strings.TrimSpace(authz[7:])
		row, err := s.Store.GetAccessToken(r.Context(), oauth.SHA256Hex(token))
		if err != nil || row == nil || row.ExpiresAt.Before(time.Now()) {
			return unauthorizedMCP()
		}
		if row.UserID == nil || *row.UserID == "" {
			if s.Env.MoodleToken == "" || s.Env.MoodleURL == "" {
				return unauthorizedMCP()
			}
			return mcpAuth{client: moodle.NewClient(s.Env.MoodleURL, s.Env.MoodleToken)}
		}
		clerkUserID, err := s.Store.ClerkUserIDByUserID(r.Context(), *row.UserID)
		if err != nil || !config.UserAllowed(s.Env.AllowedClerkUserIDs, clerkUserID) {
			return unauthorizedMCP()
		}
		cred, err := s.Store.GetCredentialByUserID(r.Context(), *row.UserID)
		if err != nil || cred == nil {
			return mcpAuth{
				userID: *row.UserID,
				status: 403,
				body: map[string]any{
					"error":   "moodle_not_linked",
					"message": "Connect a Moodle wstoken in the Moodle AI web app first",
				},
			}
		}
		plain, err := crypto.DecryptSecret(cred.Ciphertext, cred.Nonce)
		if err != nil {
			return unauthorizedMCP()
		}
		return mcpAuth{client: moodle.NewClient(cred.MoodleURL, plain), userID: *row.UserID}
	}
	return unauthorizedMCP()
}

func (s *Server) mcpServerForRequest(r *http.Request) *mcp.Server {
	client, _ := r.Context().Value(mcpAuthKey{}).(*moodle.Client)
	if client == nil {
		return nil
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "moodle-ai-mcp", Version: "0.2.0"}, nil)
	registerTools(server, client)
	return server
}

func registerTools(server *mcp.Server, client *moodle.Client) {
	mcp.AddTool(server, &mcp.Tool{Name: "get_site_info", Description: "Return Open LMS / Moodle site information for the authenticated user's token"},
		func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			data, err := client.GetSiteInfo()
			return jsonTool(data, err)
		})

	type enrolledArgs struct {
		UserID *int `json:"userid,omitempty" jsonschema:"Moodle user id; defaults to the token owner"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "get_enrolled_courses", Description: "List courses enrolled for the token user (or a specific userid)"},
		func(ctx context.Context, req *mcp.CallToolRequest, args enrolledArgs) (*mcp.CallToolResult, any, error) {
			uid := 0
			if args.UserID != nil {
				uid = *args.UserID
			} else {
				site, err := client.GetSiteInfo()
				if err != nil {
					return jsonTool(nil, err)
				}
				uid = asInt(site["userid"])
			}
			data, err := client.GetEnrolledCourses(uid)
			return jsonTool(data, err)
		})

	type contentsArgs struct {
		CourseID int `json:"courseid" jsonschema:"Moodle course id"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "get_course_contents", Description: "Get sections and modules for a course"},
		func(ctx context.Context, req *mcp.CallToolRequest, args contentsArgs) (*mcp.CallToolResult, any, error) {
			data, err := client.GetCourseContents(args.CourseID)
			return jsonTool(data, err)
		})

	type assignArgs struct {
		CourseIDs []int `json:"courseids" jsonschema:"List of Moodle course ids"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "get_user_assignments", Description: "Get assignment activities for one or more courses (normalized with duedate)"},
		func(ctx context.Context, req *mcp.CallToolRequest, args assignArgs) (*mcp.CallToolResult, any, error) {
			data, err := client.GetAssignmentsNormalized(args.CourseIDs)
			return jsonTool(data, err)
		})

	type calArgs struct {
		TimeStart *int64 `json:"timestart,omitempty"`
		TimeEnd   *int64 `json:"timeend,omitempty"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "get_calendar_events", Description: "Get calendar or action events between two unix timestamps (best-effort)"},
		func(ctx context.Context, req *mcp.CallToolRequest, args calArgs) (*mcp.CallToolResult, any, error) {
			data := client.GetCalendarEvents(args.TimeStart, args.TimeEnd)
			return jsonTool(data, nil)
		})
}

func jsonTool(data any, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
		}, nil, nil
	}
	raw, _ := json.MarshalIndent(data, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}},
	}, data, nil
}

func parseTokenBody(r *http.Request) map[string]string {
	out := map[string]string{}
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		var raw map[string]any
		_ = json.NewDecoder(r.Body).Decode(&raw)
		for k, v := range raw {
			out[k] = fmt.Sprint(v)
		}
		return out
	}
	_ = r.ParseForm()
	for k, vals := range r.Form {
		if len(vals) > 0 {
			out[k] = vals[0]
		}
	}
	return out
}

func clientCreds(r *http.Request, body map[string]string) (string, string) {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Basic ") {
		raw, err := decodeBasic(h[6:])
		if err == nil {
			return raw[0], raw[1]
		}
	}
	return body["client_id"], body["client_secret"]
}

func decodeBasic(v string) ([2]string, error) {
	decoded, err := decodeB64(v)
	if err != nil {
		return [2]string{}, err
	}
	parts := strings.SplitN(decoded, ":", 2)
	if len(parts) != 2 {
		return [2]string{}, fmt.Errorf("invalid basic")
	}
	return [2]string{parts[0], parts[1]}, nil
}

func decodeB64(v string) (string, error) {
	b, err := io.ReadAll(strings.NewReader(v))
	if err != nil {
		return "", err
	}
	decoded := make([]byte, 0)
	_ = decoded
	plain, err := b64Decode(string(b))
	return plain, err
}

func asInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
}

func Listen(env config.MCPEnv, store *db.Store) error {
	srv := New(env, store)
	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", env.Port),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return httpServer.ListenAndServe()
}
