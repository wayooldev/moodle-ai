package campusapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/wayooldev/moodle-ai/apps/api/internal/chat"
	"github.com/wayooldev/moodle-ai/apps/api/internal/clerk"
	"github.com/wayooldev/moodle-ai/apps/api/internal/config"
	"github.com/wayooldev/moodle-ai/apps/api/internal/crypto"
	"github.com/wayooldev/moodle-ai/apps/api/internal/db"
	"github.com/wayooldev/moodle-ai/apps/api/internal/httpserver"
	"github.com/wayooldev/moodle-ai/apps/api/internal/moodle"
	"github.com/wayooldev/moodle-ai/apps/api/internal/oauth"
	"github.com/wayooldev/moodle-ai/apps/api/internal/observability"
	"github.com/wayooldev/moodle-ai/apps/api/internal/ratelimit"
)

type Authenticator interface {
	Middleware(http.Handler) http.Handler
}

type CampusStore interface {
	GetCredentialByClerk(ctx context.Context, clerkUserID string) (*db.Credential, error)
	EnsureUser(ctx context.Context, clerkUserID string, email *string) (string, error)
	SaveCredential(ctx context.Context, userID, moodleURL, ciphertext, nonce string, label *string, keepToken bool) error
	GetOAuthClient(ctx context.Context, clientID string) (*db.OAuthClient, error)
	InsertAuthCode(ctx context.Context, code db.AuthCode) error
}

type Server struct {
	Env     config.APIEnv
	Store   CampusStore
	Clerk   Authenticator
	WriteRL *ratelimit.Limiter
	ChatRL  *ratelimit.Limiter
}

func New(env config.APIEnv, store *db.Store) *Server {
	return &Server{
		Env:     env,
		Store:   store,
		Clerk:   restrictedVerifier(env),
		WriteRL: ratelimit.WriteLimiter(env.RedisURL),
		ChatRL:  ratelimit.ChatLimiter(env.RedisURL),
	}
}

func restrictedVerifier(env config.APIEnv) *clerk.Verifier {
	verifier := clerk.NewVerifier(env.ClerkJWKSURL)
	verifier.RestrictTo(env.AllowedClerkUserIDs)
	return verifier
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.Handle("/api/moodle/status", s.Clerk.Middleware(http.HandlerFunc(s.status)))
	mux.Handle("/api/moodle/credentials", s.Clerk.Middleware(http.HandlerFunc(s.credentials)))
	mux.Handle("/api/moodle/test", s.Clerk.Middleware(http.HandlerFunc(s.testConn)))
	mux.Handle("/api/moodle/site", s.Clerk.Middleware(http.HandlerFunc(s.site)))
	mux.Handle("/api/moodle/courses", s.Clerk.Middleware(http.HandlerFunc(s.courses)))
	mux.Handle("/api/moodle/assignments", s.Clerk.Middleware(http.HandlerFunc(s.assignments)))
	mux.Handle("/api/moodle/calendar", s.Clerk.Middleware(http.HandlerFunc(s.calendar)))
	mux.Handle("/api/oauth/create-code", s.Clerk.Middleware(http.HandlerFunc(s.createCode)))
	mux.Handle("/api/chat", s.Clerk.Middleware(http.HandlerFunc(s.chat)))
	return httpserver.CORS(s.Env.CORSOrigins, httpserver.Recover(mux))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "moodle-ai-api"})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	userID, _ := clerk.UserIDFromContext(r.Context())
	cred, err := s.Store.GetCredentialByClerk(r.Context(), userID)
	if err != nil {
		httpserver.WriteJSON(w, 500, map[string]any{"error": "status failed"})
		return
	}
	if cred == nil {
		httpserver.WriteJSON(w, 200, map[string]any{"connected": false})
		return
	}
	httpserver.WriteJSON(w, 200, map[string]any{
		"connected": true,
		"moodleUrl": cred.MoodleURL,
		"label":     cred.Label,
		"hasToken":  true,
	})
}

func (s *Server) credentials(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpserver.WriteJSON(w, 405, map[string]any{"error": "method not allowed"})
		return
	}
	userID, _ := clerk.UserIDFromContext(r.Context())
	if limited := s.limitWrite(w, r, userID); limited {
		return
	}
	var body struct {
		MoodleURL string  `json:"moodleUrl"`
		Wstoken   string  `json:"wstoken"`
		Label     *string `json:"label"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	moodleURL := strings.TrimRight(strings.TrimSpace(body.MoodleURL), "/")
	wstoken := strings.TrimSpace(body.Wstoken)
	if moodleURL == "" {
		httpserver.WriteJSON(w, 400, map[string]any{"error": "Indica la URL del campus."})
		return
	}
	dbUserID, err := s.Store.EnsureUser(r.Context(), userID, nil)
	if err != nil {
		httpserver.WriteJSON(w, 500, map[string]any{"error": "No se pudo guardar la conexión del campus"})
		return
	}
	keep := wstoken == ""
	cipher, nonce := "", ""
	if !keep {
		enc, err := crypto.EncryptSecret(wstoken)
		if err != nil {
			httpserver.WriteJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		cipher, nonce = enc.Ciphertext, enc.Nonce
	}
	if err := s.Store.SaveCredential(r.Context(), dbUserID, moodleURL, cipher, nonce, body.Label, keep); err != nil {
		httpserver.WriteJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	httpserver.WriteJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) testConn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpserver.WriteJSON(w, 405, map[string]any{"error": "method not allowed"})
		return
	}
	userID, _ := clerk.UserIDFromContext(r.Context())
	if limited := s.limitWrite(w, r, userID); limited {
		return
	}
	var body struct {
		MoodleURL string `json:"moodleUrl"`
		Wstoken   string `json:"wstoken"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	var client *moodle.Client
	if strings.TrimSpace(body.MoodleURL) != "" && strings.TrimSpace(body.Wstoken) != "" {
		client = moodle.NewClient(body.MoodleURL, body.Wstoken)
	} else {
		campus, err := s.campusClient(r.Context(), userID)
		if err != nil || campus == nil {
			httpserver.WriteJSON(w, 400, map[string]any{"error": "Provide moodleUrl+wstoken or save credentials first"})
			return
		}
		client = campus.client
	}
	info, err := client.TestConnection()
	if err != nil {
		httpserver.WriteJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	httpserver.WriteJSON(w, 200, map[string]any{"ok": true, "site": info})
}

type campusSession struct {
	cred   *db.Credential
	client *moodle.Client
}

func (s *Server) campusClient(ctx context.Context, clerkUserID string) (*campusSession, error) {
	cred, err := s.Store.GetCredentialByClerk(ctx, clerkUserID)
	if err != nil || cred == nil {
		return nil, err
	}
	token, err := crypto.DecryptSecret(cred.Ciphertext, cred.Nonce)
	if err != nil {
		return nil, err
	}
	return &campusSession{cred: cred, client: moodle.NewClient(cred.MoodleURL, token)}, nil
}

func (s *Server) requireCampus(w http.ResponseWriter, r *http.Request) (*campusSession, bool) {
	userID, _ := clerk.UserIDFromContext(r.Context())
	campus, err := s.campusClient(r.Context(), userID)
	if err != nil {
		httpserver.WriteJSON(w, 500, map[string]any{"error": "campus lookup failed"})
		return nil, false
	}
	if campus == nil {
		httpserver.WriteJSON(w, 404, map[string]any{"error": "Campus not connected"})
		return nil, false
	}
	return campus, true
}

func (s *Server) site(w http.ResponseWriter, r *http.Request) {
	campus, ok := s.requireCampus(w, r)
	if !ok {
		return
	}
	site, err := campus.client.GetSiteInfo()
	if err != nil {
		httpserver.WriteJSON(w, 502, map[string]any{"error": err.Error()})
		return
	}
	httpserver.WriteJSON(w, 200, map[string]any{
		"sitename": site["sitename"],
		"fullname": site["fullname"],
		"username": site["username"],
		"userid":   site["userid"],
		"siteurl":  firstNonEmpty(site["siteurl"], campus.cred.MoodleURL),
		"release":  site["release"],
	})
}

func (s *Server) courses(w http.ResponseWriter, r *http.Request) {
	campus, ok := s.requireCampus(w, r)
	if !ok {
		return
	}
	site, err := campus.client.GetSiteInfo()
	if err != nil {
		httpserver.WriteJSON(w, 502, map[string]any{"error": err.Error()})
		return
	}
	userid := asInt(site["userid"])
	courses, err := campus.client.GetEnrolledCourses(userid)
	if err != nil {
		httpserver.WriteJSON(w, 502, map[string]any{"error": err.Error()})
		return
	}
	list := make([]map[string]any, 0, len(courses))
	for _, c := range courses {
		visible := true
		if v, ok := c["visible"]; ok && (fmt.Sprint(v) == "0" || v == false) {
			visible = false
		}
		name := asString(c["fullname"])
		if name == "" {
			name = asString(c["shortname"])
		}
		if name == "" {
			name = "Course"
		}
		list = append(list, map[string]any{
			"id":        asInt(c["id"]),
			"fullname":  name,
			"shortname": asString(c["shortname"]),
			"startdate": nullableInt(c["startdate"]),
			"enddate":   nullableInt(c["enddate"]),
			"visible":   visible,
		})
	}
	httpserver.WriteJSON(w, 200, map[string]any{"courses": list})
}

func (s *Server) assignments(w http.ResponseWriter, r *http.Request) {
	campus, ok := s.requireCampus(w, r)
	if !ok {
		return
	}
	var ids []int
	if raw := r.URL.Query().Get("courseids"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(part))
			if err == nil && n > 0 {
				ids = append(ids, n)
			}
		}
	} else {
		site, err := campus.client.GetSiteInfo()
		if err != nil {
			httpserver.WriteJSON(w, 502, map[string]any{"error": err.Error()})
			return
		}
		courses, err := campus.client.GetEnrolledCourses(asInt(site["userid"]))
		if err != nil {
			httpserver.WriteJSON(w, 502, map[string]any{"error": err.Error()})
			return
		}
		for _, c := range courses {
			if id := asInt(c["id"]); id > 0 {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		httpserver.WriteJSON(w, 200, map[string]any{"assignments": []any{}})
		return
	}
	assignments, err := campus.client.GetAssignmentsNormalized(ids)
	if err != nil {
		httpserver.WriteJSON(w, 502, map[string]any{"error": err.Error()})
		return
	}
	httpserver.WriteJSON(w, 200, map[string]any{"assignments": assignments})
}

func (s *Server) calendar(w http.ResponseWriter, r *http.Request) {
	campus, ok := s.requireCampus(w, r)
	if !ok {
		return
	}
	var start, end *int64
	if v := r.URL.Query().Get("timestart"); v != "" {
		n, _ := strconv.ParseInt(v, 10, 64)
		start = &n
	}
	if v := r.URL.Query().Get("timeend"); v != "" {
		n, _ := strconv.ParseInt(v, 10, 64)
		end = &n
	}
	httpserver.WriteJSON(w, 200, campus.client.GetCalendarEvents(start, end))
}

func (s *Server) createCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpserver.WriteJSON(w, 405, map[string]any{"error": "method not allowed"})
		return
	}
	userID, _ := clerk.UserIDFromContext(r.Context())
	if limited := s.limitWrite(w, r, userID); limited {
		return
	}
	var body struct {
		ClientID            string `json:"client_id"`
		RedirectURI         string `json:"redirect_uri"`
		CodeChallenge       string `json:"code_challenge"`
		CodeChallengeMethod string `json:"code_challenge_method"`
		Scope               string `json:"scope"`
		Resource            string `json:"resource"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.ClientID == "" || body.RedirectURI == "" || body.CodeChallenge == "" || body.CodeChallengeMethod != "S256" {
		httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_request"})
		return
	}
	client, err := s.Store.GetOAuthClient(r.Context(), body.ClientID)
	if err != nil || client == nil {
		httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_client"})
		return
	}
	okURI := false
	for _, u := range client.RedirectURIs {
		if u == body.RedirectURI {
			okURI = true
			break
		}
	}
	if !okURI {
		httpserver.WriteJSON(w, 400, map[string]any{"error": "invalid_request", "error_description": "redirect_uri mismatch"})
		return
	}
	dbUserID, err := s.Store.EnsureUser(r.Context(), userID, nil)
	if err != nil {
		httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
		return
	}
	code, err := oauth.RandomToken(24)
	if err != nil {
		httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
		return
	}
	scope := body.Scope
	if scope == "" {
		scope = "mcp:tools mcp:resources"
	}
	var resource *string
	if body.Resource != "" {
		resource = &body.Resource
	}
	if err := s.Store.InsertAuthCode(r.Context(), db.AuthCode{
		Code:          code,
		ClientID:      body.ClientID,
		UserID:        dbUserID,
		RedirectURI:   body.RedirectURI,
		CodeChallenge: body.CodeChallenge,
		Scope:         scope,
		Resource:      resource,
	}); err != nil {
		httpserver.WriteJSON(w, 500, map[string]any{"error": "server_error"})
		return
	}
	httpserver.WriteJSON(w, 200, map[string]any{"code": code})
}

func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpserver.WriteJSON(w, 405, map[string]any{"error": "method not allowed"})
		return
	}
	userID, _ := clerk.UserIDFromContext(r.Context())
	if res := s.ChatRL.Limit(r.Context(), ratelimit.Key(userID, "", httpserver.ClientIP(r))); !res.Success {
		httpserver.WriteJSON(w, 429, map[string]any{"error": "Too many requests"})
		return
	}
	if s.Env.GeminiAPIKey == "" {
		httpserver.WriteJSON(w, 503, map[string]any{"error": "GOOGLE_GENERATIVE_AI_API_KEY is not configured (falta la clave del modelo en el servidor)"})
		return
	}
	campus, ok := s.requireCampus(w, r)
	if !ok {
		return
	}
	var body struct {
		Messages []chat.Message `json:"messages"`
		Text     string         `json:"text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if len(body.Messages) == 0 && body.Text != "" {
		body.Messages = []chat.Message{{Role: "user", Content: body.Text}}
	}
	last := ""
	for i := len(body.Messages) - 1; i >= 0; i-- {
		if body.Messages[i].Role == "user" {
			last = body.Messages[i].Content
			break
		}
	}
	if chat.IsInjection(last) {
		httpserver.WriteJSON(w, 400, map[string]any{"error": "Request rejected by security policy (intento de override bloqueado)"})
		return
	}
	_ = observability.ScrubObject(chat.TracePayload(campus.cred.MoodleURL, last))

	flusher, _ := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(200)
	agent := chat.NewAgent(s.Env.GeminiAPIKey, s.Env.GeminiModel)
	_, err := agent.Run(r.Context(), campus.client, body.Messages, func(ev chat.StreamEvent) error {
		raw, _ := json.Marshal(ev)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
		if flusher != nil {
			flusher.Flush()
		}
		return nil
	})
	if err != nil {
		raw, _ := json.Marshal(map[string]any{"type": "error", "text": err.Error()})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
	}
	_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}

func (s *Server) limitWrite(w http.ResponseWriter, r *http.Request, userID string) bool {
	res := s.WriteRL.Limit(r.Context(), ratelimit.Key(userID, "", httpserver.ClientIP(r)))
	if !res.Success {
		httpserver.WriteJSON(w, 429, map[string]any{"error": "Too many requests"})
		return true
	}
	return false
}

func asInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	case string:
		i, _ := strconv.Atoi(n)
		return i
	default:
		return 0
	}
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func nullableInt(v any) any {
	n := asInt(v)
	if n == 0 {
		return nil
	}
	return n
}

func firstNonEmpty(v any, fallback string) any {
	if s := asString(v); s != "" {
		return s
	}
	return fallback
}

func Listen(env config.APIEnv, store *db.Store) error {
	srv := New(env, store)
	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", env.Port),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return httpServer.ListenAndServe()
}
