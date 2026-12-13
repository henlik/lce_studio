package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"software-studio/internal/store"
)

const sessionCookie = "lce_studio_session"

// AuthOptions configures deployment properties, never an authentication bypass.
// SecureCookies must be set when HTTPS terminates at an upstream reverse proxy.
type AuthOptions struct {
	SetupToken    string
	SecureCookies bool
}

func NewWithAuth(db *store.Store, webDir string, options AuthOptions) *Server {
	token := options.SetupToken
	if token == "" {
		token = rand.Text() + rand.Text()
	}
	return &Server{store: db, webDir: webDir, runs: make(chan struct{}, 2), authSlots: make(chan struct{}, 4), setupToken: token, secureCookies: options.SecureCookies}
}

// SetupToken is for the server operator's first-account setup. It is never sent
// to an unauthenticated browser or stored in application backups.
func (s *Server) SetupToken() string { return s.setupToken }

func (s *Server) allowedOrigin(r *http.Request) bool {
	if !sameOrigin(r) {
		return false
	}
	if r.Header.Get("Origin") == "" {
		return true
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil {
		return false
	}
	scheme := "http"
	if r.TLS != nil || s.secureCookies {
		scheme = "https"
	}
	return strings.EqualFold(origin.Scheme, scheme)
}

type authContextKey struct{}
type authPermissions struct {
	ManageUsers bool `json:"manageUsers"`
	Maintenance bool `json:"maintenance"`
	Write       bool `json:"write"`
}
type authState struct {
	Authenticated bool             `json:"authenticated"`
	SetupRequired bool             `json:"setupRequired"`
	User          *store.AuthUser  `json:"user,omitempty"`
	CSRFToken     string           `json:"csrfToken,omitempty"`
	Permissions   *authPermissions `json:"permissions,omitempty"`
}

func permissions(role string) authPermissions {
	return authPermissions{ManageUsers: role == "admin", Maintenance: role == "admin", Write: role == "admin" || role == "engineer"}
}
func authenticatedState(user store.AuthUser, csrf string) authState {
	p := permissions(user.Role)
	return authState{Authenticated: true, User: &user, CSRFToken: csrf, Permissions: &p}
}
func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}
func (s *Server) setSession(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	maxAge := int(time.Until(expires).Seconds())
	if token == "" {
		maxAge = -1
		expires = time.Unix(1, 0)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", HttpOnly: true, Secure: s.secureCookies || r.TLS != nil, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: maxAge})
}
func (s *Server) identity(w http.ResponseWriter, r *http.Request) (store.AuthIdentity, bool) {
	if s.store == nil {
		fail(w, 503, "Authentication storage is unavailable.", nil)
		return store.AuthIdentity{}, false
	}
	token := sessionToken(r)
	if token == "" {
		fail(w, 401, "Sign in to continue.", nil)
		return store.AuthIdentity{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	identity, err := s.store.AuthenticateSession(ctx, token)
	if errors.Is(err, store.ErrAuthInvalid) {
		s.setSession(w, r, "", time.Time{})
		fail(w, 401, "Your session ended. Sign in again.", nil)
		return identity, false
	}
	if err != nil {
		if r.Context().Err() != nil {
			fail(w, http.StatusRequestTimeout, "Studio request was cancelled or exceeded its time limit.", nil)
			return identity, false
		}
		log.Printf("authenticate session: %v", err)
		fail(w, 503, "Authentication is unavailable. Retry shortly.", nil)
		return identity, false
	}
	return identity, true
}
func csrfValid(r *http.Request, identity store.AuthIdentity) bool {
	actual := r.Header.Get("X-CSRF-Token")
	return actual != "" && subtle.ConstantTimeCompare([]byte(actual), []byte(identity.CSRFToken)) == 1
}
func unsafeMethod(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}

// These POSTs inspect supplied or installed definitions without changing the
// catalog or recording a run. All other unsafe operations need write access.
func readOnlyInspection(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case "/api/component-designs/check", "/api/component-designs/prepare":
		return true
	case "/api/configuration/compile", "/api/configuration/complete", "/api/configuration/definition", "/api/configuration/verify", "/api/configuration/compare",
		"/api/systems/resolve", "/api/systems/interfaces", "/api/systems/validate", "/api/systems/definitions/validate", "/api/systems/definitions/aspect",
		"/api/components/prepare", "/api/components/validate-bundle", "/api/data/prepare", "/api/data/validate-lock", "/api/data/compare", "/api/data/values",
		"/api/state/prepare", "/api/state/validate-lock", "/api/delivery/prepare", "/api/delivery/validate-lock", "/api/workflow/prepare", "/api/workflow/validate-lock":
		return true
	}
	return false
}

// Every API operation requires a current account. Role checks are independent
// of which editor or direct client issued a request. Unknown roles fail closed.
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	i, ok := s.identity(w, r)
	if !ok {
		return r, false
	}
	if unsafeMethod(r.Method) && !csrfValid(r, i) {
		fail(w, 403, "The request is missing a valid CSRF token. Reload and retry.", nil)
		return r, false
	}
	p := permissions(i.User.Role)
	path := r.URL.Path
	adminRoute := strings.HasPrefix(path, "/api/studio/") && path != "/api/studio/status"
	if adminRoute && !p.Maintenance || unsafeMethod(r.Method) && !readOnlyInspection(r) && !p.Write {
		fail(w, 403, "Your role does not permit this action.", nil)
		return r, false
	}
	if i.User.Role != "admin" && i.User.Role != "engineer" && i.User.Role != "viewer" {
		fail(w, 403, "Your account has no studio permissions.", nil)
		return r, false
	}
	// A cookie is shared across browser tabs. Clients use this identity to reject
	// a response if another tab switched the cookie to a different account.
	w.Header().Set("X-Studio-User", i.User.ID)
	return r.WithContext(context.WithValue(r.Context(), authContextKey{}, i)), true
}

func (s *Server) authError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrAuthInvalid):
		fail(w, 401, "Invalid username or password.", nil)
	case errors.Is(err, store.ErrAuthThrottled):
		w.Header().Set("Retry-After", "900")
		fail(w, 429, "Too many attempts. Wait before trying again.", nil)
	case errors.Is(err, store.ErrAuthConflict):
		fail(w, 409, "That username is unavailable or setup has already completed.", nil)
	case errors.Is(err, store.ErrLastAdmin):
		fail(w, 409, "Keep at least one active administrator.", nil)
	case errors.Is(err, store.ErrNotFound):
		fail(w, 404, "User not found.", nil)
	case errors.Is(err, store.ErrAuthInput):
		fail(w, 422, err.Error(), nil)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		fail(w, http.StatusRequestTimeout, "Authentication request was cancelled or exceeded its time limit.", nil)
	default:
		log.Printf("account operation: %v", err)
		fail(w, 503, "Account storage is unavailable. Retry shortly.", nil)
	}
}

func (s *Server) authAPI(w http.ResponseWriter, r *http.Request) {
	if !s.systemStoreReady(w) {
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/auth/")
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if path == "session" {
		if !method(w, r, http.MethodGet) {
			return
		}
		needs, err := s.store.AuthNeedsBootstrap(ctx)
		if err != nil {
			fail(w, 503, "Authentication storage is unavailable.", nil)
			return
		}
		if token := sessionToken(r); token != "" {
			i, err := s.store.AuthenticateSession(ctx, token)
			if err == nil {
				respond(w, 200, authenticatedState(i.User, i.CSRFToken))
				return
			}
			if !errors.Is(err, store.ErrAuthInvalid) {
				fail(w, 503, "Authentication is unavailable.", nil)
				return
			}
			s.setSession(w, r, "", time.Time{})
		}
		respond(w, 200, authState{SetupRequired: needs})
		return
	}
	if path == "login" || path == "setup" {
		if !method(w, r, http.MethodPost) {
			return
		}
		select {
		case s.authSlots <- struct{}{}:
			defer func() { <-s.authSlots }()
		default:
			fail(w, 429, "Sign-in capacity is busy. Retry shortly.", nil)
			return
		}
		var body struct {
			Username    string `json:"username"`
			DisplayName string `json:"displayName"`
			Password    string `json:"password"`
			SetupToken  string `json:"setupToken"`
		}
		if !decode(w, r, &body) {
			return
		}
		if path == "setup" {
			if body.SetupToken == "" || subtle.ConstantTimeCompare([]byte(body.SetupToken), []byte(s.setupToken)) != 1 {
				fail(w, 403, "Invalid setup token. Use the token provided by the server operator.", nil)
				return
			}
			_, err := s.store.BootstrapAdmin(ctx, store.AuthUserCreate{Username: body.Username, DisplayName: body.DisplayName, Password: body.Password, Role: "admin"})
			if err != nil {
				s.authError(w, err)
				return
			}
		}
		source, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			source = r.RemoteAddr
		}
		session, err := s.store.AuthenticateReplacingSession(ctx, body.Username, body.Password, source, sessionToken(r))
		if err != nil {
			s.authError(w, err)
			return
		}
		s.setSession(w, r, session.Token, session.ExpiresAt)
		respond(w, 200, authenticatedState(session.User, session.CSRFToken))
		return
	}
	i, ok := s.identity(w, r)
	if !ok {
		return
	}
	if unsafeMethod(r.Method) && !csrfValid(r, i) {
		fail(w, 403, "The request is missing a valid CSRF token. Reload and retry.", nil)
		return
	}
	switch {
	case path == "logout":
		if !method(w, r, http.MethodPost) {
			return
		}
		if err := s.store.RevokeAuthSession(ctx, sessionToken(r)); err != nil {
			fail(w, 503, "Could not end the session. Retry.", nil)
			return
		}
		s.setSession(w, r, "", time.Time{})
		w.WriteHeader(204)
	case path == "password":
		if !method(w, r, http.MethodPost) {
			return
		}
		var body struct {
			CurrentPassword string `json:"currentPassword"`
			NewPassword     string `json:"newPassword"`
		}
		if !decode(w, r, &body) {
			return
		}
		if _, err := s.store.ChangeAuthPassword(ctx, i.User.ID, body.CurrentPassword, body.NewPassword); err != nil {
			s.authError(w, err)
			return
		}
		s.setSession(w, r, "", time.Time{})
		w.WriteHeader(204)
	case path == "users":
		if !permissions(i.User.Role).ManageUsers {
			fail(w, 403, "Only administrators can manage users.", nil)
			return
		}
		switch r.Method {
		case http.MethodGet:
			users, err := s.store.AuthUsers(ctx)
			if err != nil {
				fail(w, 503, "Could not list users.", nil)
				return
			}
			respond(w, 200, users)
		case http.MethodPost:
			var body store.AuthUserCreate
			if !decode(w, r, &body) {
				return
			}
			u, err := s.store.CreateAuthUser(ctx, body)
			if err != nil {
				s.authError(w, err)
				return
			}
			respond(w, 201, u)
		default:
			w.Header().Set("Allow", "GET, POST")
			fail(w, 405, "Method not allowed.", nil)
		}
	case strings.HasPrefix(path, "users/"):
		if !permissions(i.User.Role).ManageUsers {
			fail(w, 403, "Only administrators can manage users.", nil)
			return
		}
		if !method(w, r, http.MethodPatch) {
			return
		}
		id := strings.TrimPrefix(path, "users/")
		if !validID(id) {
			fail(w, 404, "User not found.", nil)
			return
		}
		var body store.AuthUserUpdate
		if !decode(w, r, &body) {
			return
		}
		u, err := s.store.UpdateAuthUser(ctx, id, body)
		if err != nil {
			s.authError(w, err)
			return
		}
		respond(w, 200, u)
	default:
		fail(w, 404, "Authentication route not found.", nil)
	}
}
