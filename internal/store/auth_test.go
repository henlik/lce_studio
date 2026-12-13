package store

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"software-studio/internal/auth"
	"software-studio/internal/testutil"
)

const testAuthPassword = "correct horse battery staple"

func authStore(t *testing.T) (*Store, string) {
	t.Helper()
	url := testutil.DatabaseURL(t)
	s, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, url
}

func authAdmin(t *testing.T, s *Store) AuthUser {
	t.Helper()
	u, err := s.BootstrapAdmin(context.Background(), AuthUserCreate{Username: "admin", DisplayName: "Administrator", Password: testAuthPassword})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func authLogin(t *testing.T, s *Store, username string) AuthSession {
	t.Helper()
	session, err := s.Authenticate(context.Background(), username, testAuthPassword, "test-source")
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestAuthBootstrapIsAtomicAndCredentialsAreHashed(t *testing.T) {
	s, url := authStore(t)
	other, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	ctx := context.Background()
	if need, err := s.AuthNeedsBootstrap(ctx); err != nil || !need {
		t.Fatal(need, err)
	}
	if _, err := s.CreateAuthUser(ctx, AuthUserCreate{Username: "viewer", Password: testAuthPassword, Role: auth.RoleViewer}); !errors.Is(err, ErrAuthInput) {
		t.Fatal("non-bootstrap first account accepted", err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i, db := range []*Store{s, other} {
		wg.Add(1)
		go func(i int, db *Store) {
			defer wg.Done()
			name := []string{"first", "second"}[i]
			_, e := db.BootstrapAdmin(ctx, AuthUserCreate{Username: name, Password: testAuthPassword})
			results <- e
		}(i, db)
	}
	wg.Wait()
	close(results)
	success, conflicts := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, ErrAuthConflict) {
			conflicts++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatal(success, conflicts)
	}
	if need, err := s.AuthNeedsBootstrap(ctx); err != nil || need {
		t.Fatal(need, err)
	}
	users, err := s.AuthUsers(ctx)
	if err != nil || len(users) != 1 || users[0].Role != auth.RoleAdmin {
		t.Fatal(users, err)
	}
	var hash string
	if err = s.db.QueryRow(`SELECT password_hash FROM auth_users`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hash, testAuthPassword) || !auth.VerifyPassword(hash, testAuthPassword) {
		t.Fatal("password not securely hashed")
	}
}

func TestAuthSessionUsesCurrentRoleAndActivation(t *testing.T) {
	s, _ := authStore(t)
	ctx := context.Background()
	authAdmin(t, s)
	u, err := s.CreateAuthUser(ctx, AuthUserCreate{Username: "engineer", Password: testAuthPassword, Role: auth.RoleEngineer})
	if err != nil {
		t.Fatal(err)
	}
	session := authLogin(t, s, "engineer")
	name := "Updated engineer"
	if _, err = s.UpdateAuthUser(ctx, u.ID, AuthUserUpdate{DisplayName: &name}); err != nil {
		t.Fatal(err)
	}
	if identity, err := s.AuthenticateSession(ctx, session.Token); err != nil || identity.User.DisplayName != name {
		t.Fatal("profile change was cached", identity, err)
	}
	// Even an operator change outside the application cannot leave a role cached
	// in a session. Normal account updates additionally revoke all old sessions.
	if _, err = s.db.Exec(`UPDATE auth_users SET role='viewer' WHERE id=$1`, u.ID); err != nil {
		t.Fatal(err)
	}
	if identity, err := s.AuthenticateSession(ctx, session.Token); err != nil || identity.User.Role != auth.RoleViewer {
		t.Fatal("stale role accepted", identity, err)
	}
	if _, err = s.db.Exec(`UPDATE auth_users SET active=FALSE WHERE id=$1`, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(ctx, session.Token); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("inactive user accepted", err)
	}
}

func TestAuthSessionsHaveStableCSRFExpiryAndRevocation(t *testing.T) {
	s, _ := authStore(t)
	ctx := context.Background()
	admin := authAdmin(t, s)
	session := authLogin(t, s, "ADMIN")
	identity, err := s.AuthenticateSession(ctx, session.Token)
	if err != nil || identity.User.ID != admin.ID || identity.CSRFToken != session.CSRFToken || !auth.VerifyToken(session.CSRFToken, identity.CSRFHash) {
		t.Fatal(identity, err)
	}
	if time.Until(identity.ExpiresAt) < 11*time.Hour {
		t.Fatal("incorrect absolute expiry")
	}
	var storedToken, storedCSRF string
	if err = s.db.QueryRow(`SELECT token_hash,csrf_hash FROM auth_sessions`).Scan(&storedToken, &storedCSRF); err != nil {
		t.Fatal(err)
	}
	if storedToken == session.Token || storedCSRF == session.CSRFToken || storedToken != auth.TokenHash(session.Token) {
		t.Fatal("raw session secret persisted")
	}
	if _, err = s.AuthenticateSession(ctx, "not-a-token"); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`UPDATE auth_sessions SET last_seen=now()-interval '31 minutes'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(ctx, session.Token); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("idle expiry", err)
	}
	session = authLogin(t, s, "admin")
	if _, err = s.db.Exec(`UPDATE auth_sessions SET expires_at=now()-interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(ctx, session.Token); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("absolute expiry", err)
	}
	session = authLogin(t, s, "admin")
	if err = s.RevokeAuthSession(ctx, session.Token); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(ctx, session.Token); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("logout revocation", err)
	}
}

func TestAuthRolesActivationAndPasswordChangesRevokeSessions(t *testing.T) {
	s, _ := authStore(t)
	ctx := context.Background()
	admin := authAdmin(t, s)
	viewer, err := s.CreateAuthUser(ctx, AuthUserCreate{Username: "viewer", Password: testAuthPassword, Role: auth.RoleViewer})
	if err != nil {
		t.Fatal(err)
	}
	engineer := auth.RoleEngineer
	session := authLogin(t, s, "viewer")
	if u, err := s.UpdateAuthUser(ctx, viewer.ID, AuthUserUpdate{Role: &engineer}); err != nil || u.Role != engineer {
		t.Fatal(u, err)
	}
	if _, err = s.AuthenticateSession(ctx, session.Token); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("role change retained session", err)
	}
	session = authLogin(t, s, "viewer")
	active := false
	if _, err = s.UpdateAuthUser(ctx, viewer.ID, AuthUserUpdate{Active: &active}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(ctx, session.Token); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("inactive session", err)
	}
	if _, err = s.Authenticate(ctx, "viewer", testAuthPassword, "another-source"); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("inactive account logged in", err)
	}
	if _, err = s.UpdateAuthUser(ctx, admin.ID, AuthUserUpdate{Active: &active}); !errors.Is(err, ErrLastAdmin) {
		t.Fatal("last admin disabled", err)
	}
	if _, err = s.UpdateAuthUser(ctx, admin.ID, AuthUserUpdate{Role: &engineer}); !errors.Is(err, ErrLastAdmin) {
		t.Fatal("last admin demoted", err)
	}
	session = authLogin(t, s, "admin")
	if _, err = s.ChangeAuthPassword(ctx, admin.ID, "wrong password", testAuthPassword+" changed"); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal(err)
	}
	if _, err = s.ChangeAuthPassword(ctx, admin.ID, testAuthPassword, testAuthPassword+" changed"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(ctx, session.Token); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("password change retained session", err)
	}
	if _, err = s.Authenticate(ctx, "admin", testAuthPassword, "another-source"); !errors.Is(err, ErrAuthInvalid) {
		t.Fatal("old credential accepted", err)
	}
	if _, err = s.Authenticate(ctx, "admin", testAuthPassword+" changed", "another-source"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RecoverAuthAdmin(ctx, "viewer", testAuthPassword+" recovery"); err != nil {
		t.Fatal(err)
	}
	if recovered, err := s.Authenticate(ctx, "viewer", testAuthPassword+" recovery", "recovery-source"); err != nil || recovered.User.Role != auth.RoleAdmin || !recovered.User.Active {
		t.Fatal(recovered, err)
	}
}

func TestAuthThrottlesPersistByAccountAndSource(t *testing.T) {
	s, url := authStore(t)
	ctx := context.Background()
	authAdmin(t, s)
	for i := 0; i < 5; i++ {
		if _, err := s.Authenticate(ctx, "missing", "incorrect password", "account-source"); !errors.Is(err, ErrAuthInvalid) {
			t.Fatal(i, err)
		}
	}
	other, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err = other.Authenticate(ctx, "missing", testAuthPassword, "new-source"); !errors.Is(err, ErrAuthThrottled) {
		t.Fatal("account throttle did not persist", err)
	}
	if _, err = s.Authenticate(ctx, "admin", testAuthPassword, "admin-source"); err != nil {
		t.Fatal("unrelated account blocked", err)
	}
	for i := 0; i < 20; i++ {
		name := "missing-" + strings.Repeat("x", i+1)
		if _, err = s.Authenticate(ctx, name, "incorrect password", "one-source"); !errors.Is(err, ErrAuthInvalid) {
			t.Fatal(i, err)
		}
	}
	if _, err = other.Authenticate(ctx, "admin", testAuthPassword, "one-source"); !errors.Is(err, ErrAuthThrottled) {
		t.Fatal("source throttle did not persist", err)
	}
	if _, err = s.db.Exec(`UPDATE auth_login_attempts SET window_start=now()-interval '16 minutes',blocked_until=now()-interval '1 minute'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authenticate(ctx, "admin", testAuthPassword, "one-source"); err != nil {
		t.Fatal("expired throttle did not clear", err)
	}
}

func TestAuthLastAdminProtectedAcrossConcurrentChanges(t *testing.T) {
	s, _ := authStore(t)
	ctx := context.Background()
	first := authAdmin(t, s)
	second, err := s.CreateAuthUser(ctx, AuthUserCreate{Username: "admin-two", Password: testAuthPassword, Role: auth.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}
	viewer := auth.RoleViewer
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, id := range []string{first.ID, second.ID} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, err := s.UpdateAuthUser(ctx, id, AuthUserUpdate{Role: &viewer})
			results <- err
		}(id)
	}
	wg.Wait()
	close(results)
	success, protected := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, ErrLastAdmin) {
			protected++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || protected != 1 {
		t.Fatal(success, protected)
	}
}

func TestAuthUsersSurviveApplicationResetAndRestore(t *testing.T) {
	s, _ := authStore(t)
	ctx := context.Background()
	admin := authAdmin(t, s)
	session := authLogin(t, s, "admin")
	backup := backupNow(t, s)
	state, err := s.ReplaceStudio(ctx, backup.Epoch, backup.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if identity, err := s.AuthenticateSession(ctx, session.Token); err != nil || identity.User.ID != admin.ID {
		t.Fatal("reset replaced identities", err)
	}
	fresh, err := s.CreateStudioBackup(ctx, state.Epoch, emptyBrowser())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ReplaceStudio(ctx, fresh.Epoch, fresh.ID, &backup); err != nil {
		t.Fatal(err)
	}
	if users, err := s.AuthUsers(ctx); err != nil || len(users) != 1 || users[0].ID != admin.ID {
		t.Fatal("restore replaced identities", users, err)
	}
}
