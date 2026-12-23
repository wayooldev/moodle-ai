package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

type Credential struct {
	UserID     string
	MoodleURL  string
	Ciphertext string
	Nonce      string
	Label      *string
}

type OAuthClient struct {
	ClientID         string
	ClientSecretHash string
	RedirectURIs     []string
}

type AuthCode struct {
	Code                string
	ClientID            string
	UserID              string
	RedirectURI         string
	CodeChallenge       string
	CodeChallengeMethod string
	Scope               string
	Resource            *string
	ExpiresAt           time.Time
	UsedAt              *time.Time
}

type AccessToken struct {
	TokenHash string
	ClientID  string
	UserID    *string
	Scope     string
	Resource  *string
	GrantType string
	ExpiresAt time.Time
}

type RefreshToken struct {
	TokenHash string
	ClientID  string
	UserID    string
	Scope     string
	Resource  *string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

func Connect(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	if s != nil && s.pool != nil {
		s.pool.Close()
	}
}

func (s *Store) EnsureUser(ctx context.Context, clerkUserID string, email *string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE clerk_user_id = $1`, clerkUserID).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return "", err
	}
	err = s.pool.QueryRow(
		ctx,
		`INSERT INTO users (clerk_user_id, email) VALUES ($1, $2) RETURNING id`,
		clerkUserID, email,
	).Scan(&id)
	return id, err
}

func (s *Store) UserIDByClerk(ctx context.Context, clerkUserID string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE clerk_user_id = $1`, clerkUserID).Scan(&id)
	if err == pgx.ErrNoRows {
		return "", nil
	}
	return id, err
}

func (s *Store) GetCredentialByClerk(ctx context.Context, clerkUserID string) (*Credential, error) {
	userID, err := s.UserIDByClerk(ctx, clerkUserID)
	if err != nil || userID == "" {
		return nil, err
	}
	return s.GetCredentialByUserID(ctx, userID)
}

func (s *Store) ClerkUserIDByUserID(ctx context.Context, userID string) (string, error) {
	var clerkUserID string
	err := s.pool.QueryRow(ctx, `SELECT clerk_user_id FROM users WHERE id = $1`, userID).Scan(&clerkUserID)
	if err == pgx.ErrNoRows {
		return "", nil
	}
	return clerkUserID, err
}

func (s *Store) GetCredentialByUserID(ctx context.Context, userID string) (*Credential, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT user_id, moodle_url, wstoken_ciphertext, wstoken_nonce, label
		FROM moodle_credentials
		WHERE user_id = $1
		ORDER BY updated_at DESC
		LIMIT 1`, userID)
	var cred Credential
	if err := row.Scan(&cred.UserID, &cred.MoodleURL, &cred.Ciphertext, &cred.Nonce, &cred.Label); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &cred, nil
}

func (s *Store) SaveCredential(ctx context.Context, userID, moodleURL, ciphertext, nonce string, label *string, keepToken bool) error {
	var previousURL *string
	_ = s.pool.QueryRow(ctx, `
		SELECT moodle_url FROM moodle_credentials
		WHERE user_id = $1
		ORDER BY updated_at DESC
		LIMIT 1`, userID).Scan(&previousURL)

	if keepToken {
		if previousURL == nil {
			return fmt.Errorf("Indica la URL del campus y el token de acceso.")
		}
		_, err := s.pool.Exec(ctx, `
			UPDATE moodle_credentials
			SET moodle_url = $1, label = $2, updated_at = now()
			WHERE user_id = $3 AND moodle_url = $4`,
			moodleURL, label, userID, *previousURL)
		return err
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO moodle_credentials (user_id, moodle_url, wstoken_ciphertext, wstoken_nonce, label)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, moodle_url)
		DO UPDATE SET wstoken_ciphertext = EXCLUDED.wstoken_ciphertext,
		              wstoken_nonce = EXCLUDED.wstoken_nonce,
		              label = EXCLUDED.label,
		              updated_at = now()`,
		userID, moodleURL, ciphertext, nonce, label)
	if err != nil {
		return err
	}
	if previousURL != nil && *previousURL != moodleURL {
		_, err = s.pool.Exec(ctx, `DELETE FROM moodle_credentials WHERE user_id = $1 AND moodle_url = $2`, userID, *previousURL)
	}
	return err
}

func (s *Store) GetOAuthClient(ctx context.Context, clientID string) (*OAuthClient, error) {
	row := s.pool.QueryRow(ctx, `SELECT client_id, client_secret_hash, redirect_uris FROM oauth_clients WHERE client_id = $1`, clientID)
	var c OAuthClient
	if err := row.Scan(&c.ClientID, &c.ClientSecretHash, &c.RedirectURIs); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) InsertAuthCode(ctx context.Context, code AuthCode) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO oauth_authorization_codes
		  (code, client_id, user_id, redirect_uri, code_challenge, code_challenge_method, scope, resource, expires_at)
		VALUES ($1,$2,$3,$4,$5,'S256',$6,$7, now() + interval '10 minutes')`,
		code.Code, code.ClientID, code.UserID, code.RedirectURI, code.CodeChallenge, code.Scope, code.Resource)
	return err
}

func (s *Store) GetAuthCode(ctx context.Context, code string) (*AuthCode, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT code, client_id, user_id, redirect_uri, code_challenge, code_challenge_method, scope, resource, expires_at, used_at
		FROM oauth_authorization_codes WHERE code = $1`, code)
	var c AuthCode
	if err := row.Scan(&c.Code, &c.ClientID, &c.UserID, &c.RedirectURI, &c.CodeChallenge, &c.CodeChallengeMethod, &c.Scope, &c.Resource, &c.ExpiresAt, &c.UsedAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) MarkAuthCodeUsed(ctx context.Context, code string) error {
	_, err := s.pool.Exec(ctx, `UPDATE oauth_authorization_codes SET used_at = now() WHERE code = $1`, code)
	return err
}

func (s *Store) InsertAccessToken(ctx context.Context, token AccessToken) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO oauth_access_tokens (token_hash, client_id, user_id, scope, resource, grant_type, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		token.TokenHash, token.ClientID, token.UserID, token.Scope, token.Resource, token.GrantType, token.ExpiresAt)
	return err
}

func (s *Store) InsertRefreshToken(ctx context.Context, token RefreshToken) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO oauth_refresh_tokens (token_hash, client_id, user_id, scope, resource, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		token.TokenHash, token.ClientID, token.UserID, token.Scope, token.Resource, token.ExpiresAt)
	return err
}

func (s *Store) GetAccessToken(ctx context.Context, hash string) (*AccessToken, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT token_hash, client_id, user_id, scope, resource, grant_type, expires_at
		FROM oauth_access_tokens WHERE token_hash = $1`, hash)
	var t AccessToken
	if err := row.Scan(&t.TokenHash, &t.ClientID, &t.UserID, &t.Scope, &t.Resource, &t.GrantType, &t.ExpiresAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (s *Store) GetRefreshToken(ctx context.Context, hash string) (*RefreshToken, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT token_hash, client_id, user_id, scope, resource, expires_at, revoked_at
		FROM oauth_refresh_tokens WHERE token_hash = $1`, hash)
	var t RefreshToken
	if err := row.Scan(&t.TokenHash, &t.ClientID, &t.UserID, &t.Scope, &t.Resource, &t.ExpiresAt, &t.RevokedAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}
