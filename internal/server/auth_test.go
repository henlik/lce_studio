package server

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	sourceexamples "software-studio/examples/source"
	"software-studio/internal/auth"
	"software-studio/internal/configuration"
	"software-studio/internal/model"
	"software-studio/internal/store"
	"software-studio/internal/system"
	"software-studio/internal/testutil"
)

const httpAuthPassword = " HTTP account password 中文  "

func TestAllowedOriginIncludesDeploymentScheme(t *testing.T) {
	for _, tc := range []struct {
		name, origin         string
		secure, tls, allowed bool
	}{
		{"local HTTP", "http://example.com", false, false, true},
		{"wrong scheme", "https://example.com", false, false, false},
		{"TLS", "https://example.com", false, true, true},
		{"TLS downgrade", "http://example.com", false, true, false},
		{"HTTPS proxy", "https://example.com", true, false, true},
		{"proxy downgrade", "http://example.com", true, false, false},
		{"foreign host", "http://attacker.invalid", false, false, false},
		{"opaque origin", "null", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "http://example.com/api/auth/login", nil)
			r.Header.Set("Origin", tc.origin)
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			s := NewWithAuth(nil, "", AuthOptions{SecureCookies: tc.secure})
			if got := s.allowedOrigin(r); got != tc.allowed {
				t.Fatalf("origin %s allowed=%v", tc.origin, got)
			}
		})
	}
}

// Authentication boundary tests deliberately do not use req/attachTestAuth.
func authRequest(t *testing.T, s *Server, method, path string, body any, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	t.Helper()
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(raw))
	r.RemoteAddr = "192.0.2.10:12345"
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	if csrf != "" {
		r.Header.Set("X-CSRF-Token", csrf)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func authCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == sessionCookie && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatal("missing session cookie")
	return nil
}

func httpLogin(t *testing.T, s *Server, username, password string) (*http.Cookie, authState) {
	t.Helper()
	w := authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": username, "password": password}, nil, "")
	var state authState
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || !state.Authenticated || state.User == nil || state.CSRFToken == "" {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	return authCookie(t, w), state
}

func setupAuthServer(t *testing.T) *Server {
	t.Helper()
	db, err := store.Open(testutil.DatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewWithAuth(db, "", AuthOptions{SetupToken: strings.Repeat("setup-secret-", 4)})
}

func TestAuthHTTPUnauthenticatedAcrossAPIFamilies(t *testing.T) {
	s := testServer(t)
	for _, path := range []string{"/api/projects", "/api/runs", "/api/components", "/api/components/evaluations", "/api/data/contracts", "/api/data/validations", "/api/state/machines", "/api/state/runs", "/api/delivery/models", "/api/delivery/runs", "/api/workflow/packages", "/api/workflow/runs", "/api/systems", "/api/systems/catalog", "/api/systems/definitions", "/api/systems/executions?systemId=none", "/api/configuration/packages", "/api/studio/status", "/api/studio/backups", "/api/auth/users"} {
		if w := authRequest(t, s, "GET", path, nil, nil, ""); w.Code != 401 {
			t.Fatalf("unauthenticated %s: %d %s", path, w.Code, w.Body.String())
		}
	}
	for _, path := range []string{"/api/projects", "/api/runs", "/api/components", "/api/components/evaluate", "/api/data/validate", "/api/state/runs", "/api/delivery/runs", "/api/workflow/runs", "/api/systems/execution/run", "/api/systems/source/install", "/api/configuration/install", "/api/studio/reset", "/api/studio/restore"} {
		if w := authRequest(t, s, "POST", path, map[string]any{}, nil, ""); w.Code != 401 {
			t.Fatalf("unauthenticated write %s: %d %s", path, w.Code, w.Body.String())
		}
	}
	if w := authRequest(t, s, "GET", "/api/health", nil, nil, ""); w.Code != 200 {
		t.Fatal("public health", w.Code)
	}
	w := authRequest(t, s, "GET", "/api/auth/session", nil, nil, "")
	var state authState
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || state.Authenticated || state.SetupRequired {
		t.Fatal("session discovery", w.Code, w.Body.String())
	}
	forged := &http.Cookie{Name: sessionCookie, Value: strings.Repeat("a", 43)}
	if w := authRequest(t, s, "GET", "/api/projects", nil, forged, ""); w.Code != 401 {
		t.Fatal("forged session accepted", w.Code)
	}
}

func TestAuthHTTPRolesEnforcedOnDirectRequests(t *testing.T) {
	s := testServer(t)
	ctx := context.Background()
	for _, role := range []string{auth.RoleEngineer, auth.RoleViewer} {
		if _, err := s.store.CreateAuthUser(ctx, store.AuthUserCreate{Username: role, Password: httpAuthPassword, Role: role}); err != nil {
			t.Fatal(err)
		}
	}
	engineer, engineerState := httpLogin(t, s, "engineer", httpAuthPassword)
	viewer, viewerState := httpLogin(t, s, "viewer", httpAuthPassword)
	for _, cookie := range []*http.Cookie{engineer, viewer} {
		for _, path := range []string{"/api/projects", "/api/runs", "/api/components", "/api/data/contracts", "/api/state/machines", "/api/delivery/models", "/api/workflow/packages", "/api/systems", "/api/systems/catalog", "/api/systems/definitions", "/api/configuration/packages", "/api/studio/status"} {
			if w := authRequest(t, s, "GET", path, nil, cookie, ""); w.Code != 200 {
				t.Fatalf("read %s: %d %s", path, w.Code, w.Body.String())
			}
		}
		for _, path := range []string{"/api/studio/backups", "/api/studio/backup?id=missing", "/api/auth/users"} {
			if w := authRequest(t, s, "GET", path, nil, cookie, ""); w.Code != 403 {
				t.Fatalf("admin read permitted %s: %d", path, w.Code)
			}
		}
	}
	for _, path := range []string{"/api/projects", "/api/runs", "/api/components", "/api/components/evaluate", "/api/data/validate", "/api/state/runs", "/api/delivery/runs", "/api/workflow/runs", "/api/systems/execution/run", "/api/systems/source/install", "/api/systems/executions/missing/replays", "/api/configuration/install"} {
		if w := authRequest(t, s, "POST", path, map[string]any{}, viewer, viewerState.CSRFToken); w.Code != 403 {
			t.Fatalf("viewer write permitted %s: %d %s", path, w.Code, w.Body.String())
		}
	}
	if w := authRequest(t, s, "PUT", "/api/systems/example", map[string]any{}, viewer, viewerState.CSRFToken); w.Code != 403 {
		t.Fatal("viewer PUT", w.Code)
	}
	if w := authRequest(t, s, "DELETE", "/api/projects/example", nil, viewer, viewerState.CSRFToken); w.Code != 403 {
		t.Fatal("viewer DELETE", w.Code)
	}
	for _, path := range []string{"/api/studio/backup", "/api/studio/reset", "/api/studio/restore", "/api/studio/validate-backup", "/api/auth/users"} {
		if w := authRequest(t, s, "POST", path, map[string]any{}, engineer, engineerState.CSRFToken); w.Code != 403 {
			t.Fatalf("engineer admin write %s: %d", path, w.Code)
		}
	}
	if w := authRequest(t, s, "POST", "/api/projects", model.ExampleProject(), engineer, engineerState.CSRFToken); w.Code != 200 {
		t.Fatal("engineer save denied", w.Code, w.Body.String())
	}
	if w := req(t, s, "GET", "/api/studio/backups", nil); w.Code != 200 {
		t.Fatal("admin backup access", w.Code)
	}
}

func TestAuthHTTPCSRFSessionRotationCookieFlagsAndLogout(t *testing.T) {
	s := testServer(t)
	if _, err := s.store.CreateAuthUser(context.Background(), store.AuthUserCreate{Username: "cookie-user", Password: httpAuthPassword, Role: auth.RoleEngineer}); err != nil {
		t.Fatal(err)
	}
	cookie, state := httpLogin(t, s, "cookie-user", httpAuthPassword)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Secure || cookie.MaxAge < 11*60*60 || time.Until(cookie.Expires) < 11*time.Hour {
		t.Fatal("session cookie flags", cookie)
	}
	for _, csrf := range []string{"", "wrong"} {
		if w := authRequest(t, s, "POST", "/api/projects", model.ExampleProject(), cookie, csrf); w.Code != 403 {
			t.Fatal("invalid CSRF accepted", w.Code)
		}
	}
	if w := authRequest(t, s, "POST", "/api/projects", model.ExampleProject(), cookie, state.CSRFToken); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w := authRequest(t, s, "GET", "/api/auth/session", nil, cookie, "")
	var reloaded authState
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reloaded) != nil || reloaded.CSRFToken != state.CSRFToken {
		t.Fatal("CSRF changed after reload", w.Code, w.Body.String())
	}
	// Logging in with an existing cookie rotates that session atomically.
	w = authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": "cookie-user", "password": httpAuthPassword}, cookie, "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	rotated := authCookie(t, w)
	if rotated.Value == cookie.Value {
		t.Fatal("session token was reused")
	}
	if w := authRequest(t, s, "GET", "/api/projects", nil, cookie, ""); w.Code != 401 {
		t.Fatal("old session survived rotation", w.Code)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if w := authRequest(t, s, "POST", "/api/auth/logout", map[string]any{}, rotated, ""); w.Code != 403 {
		t.Fatal("logout omitted CSRF", w.Code)
	}
	w = authRequest(t, s, "POST", "/api/auth/logout", map[string]any{}, rotated, state.CSRFToken)
	if w.Code != 204 {
		t.Fatal("logout", w.Code, w.Body.String())
	}
	cleared := false
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookie && c.MaxAge < 0 && c.HttpOnly {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("logout did not clear cookie")
	}
	if w := authRequest(t, s, "GET", "/api/projects", nil, rotated, ""); w.Code != 401 {
		t.Fatal("logged-out session accepted", w.Code)
	}
	secure := NewWithAuth(s.store, "", AuthOptions{SecureCookies: true})
	secureCookie, _ := httpLogin(t, secure, "cookie-user", httpAuthPassword)
	if !secureCookie.Secure {
		t.Fatal("HTTPS proxy cookie is not secure")
	}
}

func TestAuthHTTPSetupRequiresOperatorSecretAndOnlyOneAdmin(t *testing.T) {
	s := setupAuthServer(t)
	w := authRequest(t, s, "GET", "/api/auth/session", nil, nil, "")
	var state authState
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || !state.SetupRequired || strings.Contains(w.Body.String(), s.SetupToken()) {
		t.Fatal("setup discovery leaked secret", w.Code, w.Body.String())
	}
	for _, token := range []string{"", "incorrect", strings.Repeat("x", len(s.SetupToken()))} {
		if w := authRequest(t, s, "POST", "/api/auth/setup", map[string]string{"username": "admin", "password": httpAuthPassword, "setupToken": token}, nil, ""); w.Code != 403 {
			t.Fatal("invalid setup secret", w.Code, w.Body.String())
		}
	}
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for _, username := range []string{"admin-first", "admin-second"} {
		wg.Add(1)
		go func(username string) {
			defer wg.Done()
			w := authRequest(t, s, "POST", "/api/auth/setup", map[string]string{"username": username, "password": httpAuthPassword, "setupToken": s.SetupToken()}, nil, "")
			codes <- w.Code
		}(username)
	}
	wg.Wait()
	close(codes)
	success, conflicts := 0, 0
	for code := range codes {
		if code == 200 {
			success++
		} else if code == 409 {
			conflicts++
		} else {
			t.Fatal("bootstrap race status", code)
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatal(success, conflicts)
	}
	if users, err := s.store.AuthUsers(context.Background()); err != nil || len(users) != 1 || users[0].Role != auth.RoleAdmin {
		t.Fatal("bootstrap was not atomic", users, err)
	}
}

func TestAuthHTTPUserAdministrationRevokesAccessAndProtectsLastAdmin(t *testing.T) {
	s := testServer(t)
	w := req(t, s, "POST", "/api/auth/users", store.AuthUserCreate{Username: "managed", DisplayName: "Managed user", Password: httpAuthPassword, Role: auth.RoleEngineer})
	var user store.AuthUser
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &user) != nil {
		t.Fatal(w.Code, w.Body.String())
	}
	cookie, state := httpLogin(t, s, "managed", httpAuthPassword)
	if w := authRequest(t, s, "PATCH", "/api/auth/users/"+user.ID, map[string]any{"role": "admin"}, cookie, state.CSRFToken); w.Code != 403 {
		t.Fatal("engineer self-elevated", w.Code)
	}
	if w := req(t, s, "PATCH", "/api/auth/users/"+user.ID, map[string]any{"role": "viewer"}); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := authRequest(t, s, "GET", "/api/projects", nil, cookie, ""); w.Code != 401 {
		t.Fatal("demotion retained session", w.Code)
	}
	cookie, state = httpLogin(t, s, "managed", httpAuthPassword)
	if state.User.Role != auth.RoleViewer {
		t.Fatal("stale role", state.User)
	}
	if w := req(t, s, "PATCH", "/api/auth/users/"+user.ID, map[string]any{"active": false}); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := authRequest(t, s, "GET", "/api/projects", nil, cookie, ""); w.Code != 401 {
		t.Fatal("deactivation retained session", w.Code)
	}
	if w := authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": "managed", "password": httpAuthPassword}, nil, ""); w.Code != 401 {
		t.Fatal("inactive login", w.Code)
	}
	users, err := s.store.AuthUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var admin store.AuthUser
	for _, u := range users {
		if u.Role == auth.RoleAdmin {
			admin = u
		}
	}
	for _, patch := range []map[string]any{{"role": "viewer"}, {"active": false}} {
		if w := req(t, s, "PATCH", "/api/auth/users/"+admin.ID, patch); w.Code != 409 {
			t.Fatal("last admin protection", w.Code, w.Body.String())
		}
	}
	if w := req(t, s, "PATCH", "/api/auth/users/"+admin.ID, map[string]any{"role": nil, "active": nil, "password": nil}); w.Code != 200 {
		t.Fatal("null optional fields must not erase credentials", w.Code, w.Body.String())
	}
	if w := req(t, s, "GET", "/api/auth/users", nil); w.Code != 200 || strings.Contains(w.Body.String(), "password") || strings.Contains(w.Body.String(), "csrf") || strings.Contains(w.Body.String(), httpAuthPassword) {
		t.Fatal("user listing leaked credentials", w.Code, w.Body.String())
	}
}

func TestAuthHTTPPasswordChangeRevokesAllSessionsAndErrorsAreOpaque(t *testing.T) {
	s := testServer(t)
	if _, err := s.store.CreateAuthUser(context.Background(), store.AuthUserCreate{Username: "password-user", Password: httpAuthPassword, Role: auth.RoleViewer}); err != nil {
		t.Fatal(err)
	}
	first, state := httpLogin(t, s, "password-user", httpAuthPassword)
	second, _ := httpLogin(t, s, "password-user", httpAuthPassword)
	if w := authRequest(t, s, "POST", "/api/auth/password", map[string]string{"currentPassword": "wrong", "newPassword": "new secure password 中文"}, first, state.CSRFToken); w.Code != 401 {
		t.Fatal("wrong password changed credential", w.Code)
	}
	if w := authRequest(t, s, "POST", "/api/auth/password", map[string]string{"currentPassword": httpAuthPassword, "newPassword": "short"}, first, state.CSRFToken); w.Code != 422 {
		t.Fatal("password policy", w.Code)
	}
	if w := authRequest(t, s, "POST", "/api/auth/password", map[string]string{"currentPassword": httpAuthPassword, "newPassword": "new secure password 中文"}, first, state.CSRFToken); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, cookie := range []*http.Cookie{first, second} {
		if w := authRequest(t, s, "GET", "/api/projects", nil, cookie, ""); w.Code != 401 {
			t.Fatal("password change retained session", w.Code)
		}
	}
	if w := authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": "password-user", "password": httpAuthPassword}, nil, ""); w.Code != 401 {
		t.Fatal("old password accepted", w.Code)
	}
	httpLogin(t, s, "password-user", "new secure password 中文")
	w := httptest.NewRecorder()
	s.authError(w, errors.New("private database diagnostic"))
	if w.Code != 503 || strings.Contains(w.Body.String(), "private database") {
		t.Fatal("internal auth error leaked", w.Code, w.Body.String())
	}
}

func TestAuthHTTPFailedLoginsDoNotEnumerateAndThrottlePersists(t *testing.T) {
	s := testServer(t)
	missing := authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": "missing-user", "password": "incorrect password"}, nil, "")
	existing := authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": "test-admin", "password": "incorrect password"}, nil, "")
	if missing.Code != 401 || existing.Code != 401 || missing.Body.String() != existing.Body.String() {
		t.Fatal("login enumerates account existence", missing.Code, existing.Code)
	}
	for i := 0; i < 4; i++ {
		if w := authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": "missing-user", "password": "incorrect password"}, nil, ""); w.Code != 401 {
			t.Fatal(i, w.Code)
		}
	}
	if w := authRequest(t, s, "POST", "/api/auth/login", map[string]string{"username": "missing-user", "password": "incorrect password"}, nil, ""); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal("persistent throttle", w.Code, w.Body.String())
	}
	for _, body := range []map[string]any{{"username": 1, "password": "secret"}, {"username": "test-admin", "password": "secret", "admin": true}} {
		if w := authRequest(t, s, "POST", "/api/auth/login", body, nil, ""); w.Code != 400 {
			t.Fatal("malformed login accepted", w.Code)
		}
	}
	for i := 0; i < cap(s.authSlots); i++ {
		s.authSlots <- struct{}{}
	}
	w := authRequest(t, s, "POST", "/api/auth/login", map[string]any{}, nil, "")
	for i := 0; i < cap(s.authSlots); i++ {
		<-s.authSlots
	}
	if w.Code != 429 {
		t.Fatal("login capacity", w.Code)
	}
}

func TestAuthHTTPCrossOriginCredentialsRejected(t *testing.T) {
	s := testServer(t)
	for _, path := range []string{"/api/auth/login", "/api/auth/setup", "/api/auth/logout", "/api/auth/password", "/api/auth/users"} {
		r := httptest.NewRequest("POST", "http://example.com"+path, strings.NewReader(`{}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://attacker.invalid")
		attachTestAuth(s, r)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("cross-origin credential action %s: %d", path, w.Code)
		}
	}
}

func TestAuthHTTPViewerInspectionsDoNotPersistApplicationData(t *testing.T) {
	s := testServer(t)
	ctx := context.Background()
	if _, err := s.store.CreateAuthUser(ctx, store.AuthUserCreate{Username: "inspector", Password: httpAuthPassword, Role: auth.RoleViewer}); err != nil {
		t.Fatal(err)
	}
	cookie, state := httpLogin(t, s, "inspector", httpAuthPassword)
	bundle, root, _ := compositeExample(t)
	dataLock, _ := dataHTTPExample(t)
	if _, _, err := s.store.InstallDataContract(ctx, dataLock.Contract); err != nil {
		t.Fatal(err)
	}
	aspect := system.AspectRef{Slot: "data", Kind: "data", ID: dataLock.Contract.ID, Version: dataLock.Contract.Version, Digest: dataLock.Digest}
	definition := system.ComponentDefinition{SchemaVersion: 1, ID: "test.viewer-definition", Version: "1.0.0", Name: "Viewer inspection", Aspects: []system.AspectRef{aspect}}
	stateLock := stateHTTPExample(t).Machine
	deliveryLock := deliveryHTTPExample(t).Model
	workflowLock := workflowHTTPExample(t).Workflow
	componentDraft := map[string]any{"schemaVersion": 1, "root": "test.viewer-component", "definitions": []any{
		map[string]any{"id": "test.viewer-component", "version": "1.0.0", "name": "Viewer draft", "description": "", "ports": []any{}, "aspects": []any{}, "children": []any{}, "connections": []any{}},
	}}
	project, err := configuration.MigrateLegacy(sourceexamples.StockReservation)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := configuration.Pack(ctx, "test.viewer-package", "1.0.0", project, false)
	if err != nil {
		t.Fatal(err)
	}
	status, err := s.store.StudioStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	browser := store.BrowserBackup{Drafts: []store.BrowserDraft{}, Preferences: map[string]string{}}
	before, err := s.store.CreateStudioBackup(ctx, status.Epoch, browser)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path string
		body any
		want int
	}{
		{"/api/configuration/compile", map[string]any{"project": project}, 200},
		{"/api/configuration/complete", map[string]any{"project": project, "file": project.Entry}, 200},
		{"/api/configuration/definition", map[string]any{"project": project, "file": project.Entry, "offset": 0}, 422},
		{"/api/configuration/verify", map[string]any{"package": pkg}, 200},
		{"/api/configuration/compare", map[string]any{"previous": pkg, "package": pkg}, 200},
		{"/api/systems/resolve", system.ReceptionExample(), 200},
		{"/api/systems/interfaces", system.ReceptionExample(), 200},
		{"/api/systems/validate", system.ReceptionExample(), 200},
		{"/api/systems/definitions/validate", definition, 200},
		{"/api/systems/definitions/aspect", aspect, 200},
		{"/api/components/prepare", map[string]any{"package": root, "dependencies": componentDependencies(bundle)}, 200},
		{"/api/components/validate-bundle", bundle, 200},
		{"/api/component-designs/check", componentDraft, 200},
		{"/api/component-designs/prepare", componentDraft, 200},
		{"/api/data/prepare", dataLock.Contract, 200},
		{"/api/data/validate-lock", dataLock, 200},
		{"/api/data/compare", map[string]any{"old": dataLock, "new": dataLock}, 200},
		{"/api/data/values", map[string]any{"contracts": []model.DataContractLock{dataLock}, "values": map[string]model.TypedValue{}}, 200},
		{"/api/state/prepare", stateLock.Machine, 200},
		{"/api/state/validate-lock", stateLock, 200},
		{"/api/delivery/prepare", deliveryLock.Model, 200},
		{"/api/delivery/validate-lock", deliveryLock, 200},
		{"/api/workflow/prepare", workflowLock.Workflow, 200},
		{"/api/workflow/validate-lock", workflowLock, 200},
	}
	for _, tc := range cases {
		if w := authRequest(t, s, "POST", tc.path, tc.body, cookie, state.CSRFToken); w.Code != tc.want {
			t.Fatalf("viewer inspection %s: want%d got%d %s", tc.path, tc.want, w.Code, w.Body.String())
		}
	}
	if w := authRequest(t, s, "POST", "/api/configuration/compile", map[string]any{"project": project}, cookie, ""); w.Code != 403 {
		t.Fatal("inspection omitted CSRF", w.Code)
	}
	for _, path := range []string{"/api/configuration/run", "/api/configuration/patch", "/api/configuration/format", "/api/components/test", "/api/data/check", "/api/state/check", "/api/delivery/check", "/api/workflow/check"} {
		if w := authRequest(t, s, "POST", path, map[string]any{}, cookie, state.CSRFToken); w.Code != 403 {
			t.Fatalf("viewer executed or edited %s: %d", path, w.Code)
		}
	}
	after, err := s.store.CreateStudioBackup(ctx, status.Epoch, browser)
	if err != nil {
		t.Fatal(err)
	}
	if before.DatabaseHash != after.DatabaseHash {
		t.Fatal("viewer inspections changed application catalogs, models or recorded evidence")
	}
}
