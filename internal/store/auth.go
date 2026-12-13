package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"software-studio/internal/auth"
)

const (
	AuthSessionLifetime    = 12 * time.Hour
	AuthSessionIdleTimeout = 30 * time.Minute
	authAttemptWindow      = 15 * time.Minute
	maxAuthUsers           = 200
)

var (
	ErrAuthInvalid   = errors.New("invalid credentials or expired session")
	ErrAuthThrottled = errors.New("too many sign-in attempts; try again later")
	ErrAuthConflict  = errors.New("account already exists or bootstrap is complete")
	ErrLastAdmin     = errors.New("the last active administrator cannot be disabled or demoted")
	ErrAuthInput     = auth.ErrValidation
)

type AuthUser struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Active      bool   `json:"active"`
	CreatedAt   string `json:"createdAt"`
}

type AuthUserCreate struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	Role        string `json:"role"`
}

type AuthUserUpdate struct {
	DisplayName *string `json:"displayName,omitempty"`
	Role        *string `json:"role,omitempty"`
	Active      *bool   `json:"active,omitempty"`
	Password    *string `json:"password,omitempty"`
}

type AuthSession struct {
	Token     string    `json:"-"`
	CSRFToken string    `json:"csrfToken"`
	User      AuthUser  `json:"user"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type AuthIdentity struct {
	User      AuthUser  `json:"user"`
	CSRFToken string    `json:"csrfToken"`
	CSRFHash  string    `json:"-"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// Identity/session tables are deliberately outside studioTables: application
// reset/restore cannot erase accounts, reinstate old credentials, or resurrect sessions.
func initializeAuth(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS auth_users (
 id TEXT PRIMARY KEY, username TEXT NOT NULL UNIQUE, display_name TEXT NOT NULL,
 password_hash TEXT NOT NULL, role TEXT NOT NULL CHECK(role IN ('admin','engineer','viewer')),
 active BOOLEAN NOT NULL DEFAULT TRUE, created_at TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE IF NOT EXISTS auth_sessions (
 token_hash TEXT PRIMARY KEY, csrf_hash TEXT NOT NULL, user_id TEXT NOT NULL REFERENCES auth_users(id) ON DELETE CASCADE,
 created_at TIMESTAMPTZ NOT NULL, last_seen TIMESTAMPTZ NOT NULL, expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS auth_sessions_user ON auth_sessions(user_id,created_at);
CREATE INDEX IF NOT EXISTS auth_sessions_expiry ON auth_sessions(expires_at);
CREATE TABLE IF NOT EXISTS auth_login_attempts (
 key_hash TEXT PRIMARY KEY, failures INTEGER NOT NULL, window_start TIMESTAMPTZ NOT NULL,
 blocked_until TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS auth_login_attempts_updated ON auth_login_attempts(updated_at);
`)
	return err
}

func scanAuthUser(row rowScanner) (AuthUser, error) {
	var u AuthUser
	var at time.Time
	err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.Active, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	if err != nil {
		return u, err
	}
	u.CreatedAt = at.UTC().Format(time.RFC3339Nano)
	return u, nil
}

const authUserColumns = "id,username,display_name,role,active,created_at"

func authDisplayName(value, username string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = username
	}
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > 120 {
		return "", fmt.Errorf("%w: display name must contain at most 120 characters", ErrAuthInput)
	}
	return value, nil
}

func authAccountTx(ctx context.Context, db *sql.DB) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1279477075,41)`); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	return tx, nil
}

func (s *Store) AuthNeedsBootstrap(ctx context.Context) (bool, error) {
	var any bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM auth_users)`).Scan(&any)
	return !any, err
}

func (s *Store) BootstrapAdmin(ctx context.Context, in AuthUserCreate) (AuthUser, error) {
	in.Role = auth.RoleAdmin
	return s.createAuthUser(ctx, in, true)
}

func (s *Store) CreateAuthUser(ctx context.Context, in AuthUserCreate) (AuthUser, error) {
	return s.createAuthUser(ctx, in, false)
}

func (s *Store) createAuthUser(ctx context.Context, in AuthUserCreate, bootstrap bool) (AuthUser, error) {
	in.Username = auth.NormalizeUsername(in.Username)
	if err := auth.ValidateUsername(in.Username); err != nil {
		return AuthUser{}, err
	}
	if !auth.ValidRole(in.Role) {
		return AuthUser{}, fmt.Errorf("%w: role must be admin, engineer or viewer", ErrAuthInput)
	}
	name, err := authDisplayName(in.DisplayName, in.Username)
	if err != nil {
		return AuthUser{}, err
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return AuthUser{}, err
	}
	id, err := auth.RandomToken()
	if err != nil {
		return AuthUser{}, err
	}
	tx, err := authAccountTx(ctx, s.db)
	if err != nil {
		return AuthUser{}, err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM auth_users`).Scan(&count); err != nil {
		return AuthUser{}, err
	}
	if bootstrap && count != 0 {
		return AuthUser{}, ErrAuthConflict
	}
	if !bootstrap && count == 0 {
		return AuthUser{}, fmt.Errorf("%w: bootstrap the first administrator before creating other accounts", ErrAuthInput)
	}
	if count >= maxAuthUsers {
		return AuthUser{}, fmt.Errorf("%w: account catalog supports at most 200 users", ErrAuthInput)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	_, err = tx.ExecContext(ctx, `INSERT INTO auth_users(id,username,display_name,password_hash,role,active,created_at,updated_at) VALUES($1,$2,$3,$4,$5,TRUE,$6,$6)`, id, in.Username, name, hash, in.Role, now)
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return AuthUser{}, ErrAuthConflict
		}
		return AuthUser{}, err
	}
	if err = tx.Commit(); err != nil {
		return AuthUser{}, err
	}
	return AuthUser{ID: id, Username: in.Username, DisplayName: name, Role: in.Role, Active: true, CreatedAt: now.Format(time.RFC3339Nano)}, nil
}

func (s *Store) AuthUsers(ctx context.Context) ([]AuthUser, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+authUserColumns+` FROM auth_users ORDER BY username COLLATE "C"`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuthUser{}
	for rows.Next() {
		u, err := scanAuthUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) UpdateAuthUser(ctx context.Context, id string, in AuthUserUpdate) (AuthUser, error) {
	var hash string
	var err error
	if in.Password != nil {
		hash, err = auth.HashPassword(*in.Password)
		if err != nil {
			return AuthUser{}, err
		}
	}
	if in.Role != nil && !auth.ValidRole(*in.Role) {
		return AuthUser{}, fmt.Errorf("%w: role must be admin, engineer or viewer", ErrAuthInput)
	}
	tx, err := authAccountTx(ctx, s.db)
	if err != nil {
		return AuthUser{}, err
	}
	defer tx.Rollback()
	u, err := scanAuthUser(tx.QueryRowContext(ctx, `SELECT `+authUserColumns+` FROM auth_users WHERE id=$1 FOR UPDATE`, id))
	if err != nil {
		return u, err
	}
	oldRole, oldActive := u.Role, u.Active
	if in.Role != nil {
		u.Role = *in.Role
	}
	if in.Active != nil {
		u.Active = *in.Active
	}
	if in.DisplayName != nil {
		u.DisplayName, err = authDisplayName(*in.DisplayName, u.Username)
		if err != nil {
			return u, err
		}
	}
	if oldRole == auth.RoleAdmin && oldActive && (u.Role != auth.RoleAdmin || !u.Active) {
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM auth_users WHERE role='admin' AND active`).Scan(&count); err != nil {
			return u, err
		}
		if count <= 1 {
			return AuthUser{}, ErrLastAdmin
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE auth_users SET display_name=$2,role=$3,active=$4,password_hash=CASE WHEN $5='' THEN password_hash ELSE $5 END,updated_at=$6 WHERE id=$1`, id, u.DisplayName, u.Role, u.Active, hash, time.Now().UTC()); err != nil {
		return AuthUser{}, err
	}
	if oldRole != u.Role || oldActive != u.Active || in.Password != nil {
		if _, err = tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE user_id=$1`, id); err != nil {
			return AuthUser{}, err
		}
	}
	return u, tx.Commit()
}

func (s *Store) ChangeAuthPassword(ctx context.Context, id, current, next string) (AuthUser, error) {
	if err := auth.ValidatePassword(next); err != nil {
		return AuthUser{}, err
	}
	tx, err := authAccountTx(ctx, s.db)
	if err != nil {
		return AuthUser{}, err
	}
	defer tx.Rollback()
	u, err := scanAuthUser(tx.QueryRowContext(ctx, `SELECT `+authUserColumns+` FROM auth_users WHERE id=$1 FOR UPDATE`, id))
	if errors.Is(err, ErrNotFound) {
		return AuthUser{}, ErrAuthInvalid
	}
	if err != nil {
		return AuthUser{}, err
	}
	var old string
	if err = tx.QueryRowContext(ctx, `SELECT password_hash FROM auth_users WHERE id=$1`, id).Scan(&old); err != nil {
		return AuthUser{}, err
	}
	if !u.Active || !auth.VerifyPassword(old, current) {
		return AuthUser{}, ErrAuthInvalid
	}
	hash, err := auth.HashPassword(next)
	if err != nil {
		return AuthUser{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE auth_users SET password_hash=$2,updated_at=$3 WHERE id=$1`, id, hash, time.Now().UTC()); err != nil {
		return AuthUser{}, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE user_id=$1`, id); err != nil {
		return AuthUser{}, err
	}
	return u, tx.Commit()
}

// RecoverAuthAdmin is an operator-only entry point for the local CLI, never an
// HTTP recovery mechanism. It requires direct database access and revokes sessions.
func (s *Store) RecoverAuthAdmin(ctx context.Context, username, password string) (AuthUser, error) {
	username = auth.NormalizeUsername(username)
	if err := auth.ValidateUsername(username); err != nil {
		return AuthUser{}, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return AuthUser{}, err
	}
	tx, err := authAccountTx(ctx, s.db)
	if err != nil {
		return AuthUser{}, err
	}
	defer tx.Rollback()
	u, err := scanAuthUser(tx.QueryRowContext(ctx, `SELECT `+authUserColumns+` FROM auth_users WHERE username=$1 FOR UPDATE`, username))
	if err != nil {
		return u, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE auth_users SET password_hash=$2,role='admin',active=TRUE,updated_at=$3 WHERE id=$1`, u.ID, hash, time.Now().UTC()); err != nil {
		return AuthUser{}, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE user_id=$1`, u.ID); err != nil {
		return AuthUser{}, err
	}
	u.Role, u.Active = auth.RoleAdmin, true
	return u, tx.Commit()
}

// All login attempts share a database transaction lock. This bounds expensive
// password derivations per schema and makes persistent account/source throttles
// effective even across cooperating server processes and concurrent requests.
func (s *Store) Authenticate(ctx context.Context, username, password, source string) (AuthSession, error) {
	return s.authenticate(ctx, username, password, source, "")
}

// AuthenticateReplacingSession rotates a browser's previous session atomically
// with issuing the new one. A failed revocation cannot be presented as success.
func (s *Store) AuthenticateReplacingSession(ctx context.Context, username, password, source, oldToken string) (AuthSession, error) {
	return s.authenticate(ctx, username, password, source, oldToken)
}

func (s *Store) authenticate(ctx context.Context, username, password, source, oldToken string) (AuthSession, error) {
	username = auth.NormalizeUsername(username)
	if len(username) > 256 || len(password) > 512 || len(source) > 512 {
		return AuthSession{}, ErrAuthInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AuthSession{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1279477075,40)`); err != nil {
		return AuthSession{}, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	if err = cleanupAuth(ctx, tx, now); err != nil {
		return AuthSession{}, err
	}
	sourceKey, accountKey := auth.TokenHash("source\x00"+source), auth.TokenHash("account\x00"+username)
	// Check the source before allocating an account key, so a blocked source cannot
	// fill the throttle table merely by changing its submitted username.
	for _, key := range []string{sourceKey, accountKey} {
		if _, err = tx.ExecContext(ctx, `INSERT INTO auth_login_attempts(key_hash,failures,window_start,blocked_until,updated_at) VALUES($1,0,$2,$3,$2) ON CONFLICT(key_hash) DO NOTHING`, key, now, time.Unix(0, 0).UTC()); err != nil {
			return AuthSession{}, err
		}
		var blocked time.Time
		if err = tx.QueryRowContext(ctx, `SELECT blocked_until FROM auth_login_attempts WHERE key_hash=$1`, key).Scan(&blocked); err != nil {
			return AuthSession{}, err
		}
		if blocked.After(now) {
			return AuthSession{}, ErrAuthThrottled
		}
	}
	var u AuthUser
	var hash string
	var created time.Time
	err = tx.QueryRowContext(ctx, `SELECT id,username,display_name,role,active,created_at,password_hash FROM auth_users WHERE username=$1 FOR UPDATE`, username).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.Active, &created, &hash)
	found := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return AuthSession{}, err
	}
	if !found {
		hash = auth.DummyPasswordHash
	}
	verified := auth.VerifyPassword(hash, password)
	if !found || !u.Active || !verified {
		for i, key := range []string{sourceKey, accountKey} {
			limit := 20
			if i == 1 {
				limit = 5
			}
			_, err = tx.ExecContext(ctx, `UPDATE auth_login_attempts SET failures=CASE WHEN window_start<=$2 THEN 1 ELSE failures+1 END,window_start=CASE WHEN window_start<=$2 THEN $3 ELSE window_start END,blocked_until=CASE WHEN (CASE WHEN window_start<=$2 THEN 1 ELSE failures+1 END)>=$4 THEN $5 ELSE blocked_until END,updated_at=$3 WHERE key_hash=$1`, key, now.Add(-authAttemptWindow), now, limit, now.Add(authAttemptWindow))
			if err != nil {
				return AuthSession{}, err
			}
		}
		if err = tx.Commit(); err != nil {
			return AuthSession{}, err
		}
		return AuthSession{}, ErrAuthInvalid
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM auth_login_attempts WHERE key_hash=$1`, accountKey); err != nil {
		return AuthSession{}, err
	}
	token, err := auth.RandomToken()
	if err != nil {
		return AuthSession{}, err
	}
	csrf := auth.CSRFToken(token)
	expires := now.Add(AuthSessionLifetime)
	// Keep at most twenty live sessions per account, expiring the oldest first.
	if _, err = tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash IN (SELECT token_hash FROM auth_sessions WHERE user_id=$1 ORDER BY created_at DESC,token_hash DESC OFFSET 19)`, u.ID); err != nil {
		return AuthSession{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO auth_sessions(token_hash,csrf_hash,user_id,created_at,last_seen,expires_at) VALUES($1,$2,$3,$4,$4,$5)`, auth.TokenHash(token), auth.TokenHash(csrf), u.ID, now, expires); err != nil {
		return AuthSession{}, err
	}
	if oldToken != "" {
		if _, err = tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash=$1`, auth.TokenHash(oldToken)); err != nil {
			return AuthSession{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return AuthSession{}, err
	}
	u.CreatedAt = created.UTC().Format(time.RFC3339Nano)
	return AuthSession{Token: token, CSRFToken: csrf, User: u, ExpiresAt: expires}, nil
}

func cleanupAuth(ctx context.Context, tx *sql.Tx, now time.Time) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash IN (SELECT token_hash FROM auth_sessions WHERE expires_at<=$1 OR last_seen<=$2 ORDER BY expires_at LIMIT 100)`, now, now.Add(-AuthSessionIdleTimeout)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM auth_login_attempts WHERE key_hash IN (SELECT key_hash FROM auth_login_attempts WHERE updated_at<$1 ORDER BY updated_at LIMIT 100)`, now.Add(-24*time.Hour))
	return err
}

func (s *Store) AuthenticateSession(ctx context.Context, token string) (AuthIdentity, error) {
	if len(token) != 43 {
		return AuthIdentity{}, ErrAuthInvalid
	}
	var out AuthIdentity
	var created time.Time
	now := time.Now().UTC()
	err := s.db.QueryRowContext(ctx, `UPDATE auth_sessions s SET last_seen=GREATEST(s.last_seen,$2) FROM auth_users u WHERE s.user_id=u.id AND s.token_hash=$1 AND u.active AND s.expires_at>$2 AND s.last_seen>$3 RETURNING u.id,u.username,u.display_name,u.role,u.active,u.created_at,s.csrf_hash,s.expires_at`, auth.TokenHash(token), now, now.Add(-AuthSessionIdleTimeout)).Scan(&out.User.ID, &out.User.Username, &out.User.DisplayName, &out.User.Role, &out.User.Active, &created, &out.CSRFHash, &out.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrAuthInvalid
	}
	if err != nil {
		return out, err
	}
	out.User.CreatedAt = created.UTC().Format(time.RFC3339Nano)
	out.CSRFToken = auth.CSRFToken(token)
	if !auth.VerifyToken(out.CSRFToken, out.CSRFHash) {
		return AuthIdentity{}, ErrAuthInvalid
	}
	return out, nil
}

func (s *Store) RevokeAuthSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash=$1`, auth.TokenHash(token))
	return err
}
