package auth

import (
	"strings"
	"testing"
)

func TestPasswordsUseSaltAndVerifyExactUnicode(t *testing.T) {
	password := "  vingt caractères ☃ 中文  "
	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || strings.Contains(first, password) {
		t.Fatal("credential salt or encoding")
	}
	if !VerifyPassword(first, password) || VerifyPassword(first, strings.TrimSpace(password)) || VerifyPassword(first, password+"x") {
		t.Fatal("exact password verification")
	}
	if VerifyPassword("broken", password) || VerifyPassword(DummyPasswordHash, password) {
		t.Fatal("invalid credential accepted")
	}
}

func TestPasswordPolicyAndRoles(t *testing.T) {
	for _, value := range []string{"", "short password", strings.Repeat("é", 129), string([]byte{0xff})} {
		if ValidatePassword(value) == nil {
			t.Fatalf("accepted invalid length/encoding: %q", value)
		}
	}
	for _, value := range []string{strings.Repeat(" ", 15), strings.Repeat("中", 128), "correct horse battery staple"} {
		if err := ValidatePassword(value); err != nil {
			t.Fatal(err)
		}
	}
	if NormalizeUsername("  ALICE.Test ") != "alice.test" || ValidateUsername("alice.test") != nil || ValidateUsername("a b") == nil {
		t.Fatal("username policy")
	}
	for _, role := range []string{RoleAdmin, RoleEngineer, RoleViewer} {
		if !ValidRole(role) {
			t.Fatal(role)
		}
	}
	if ValidRole("owner") {
		t.Fatal("unknown role")
	}
}

func TestTokensAndStableSeparatedCSRF(t *testing.T) {
	token, err := RandomToken()
	if err != nil {
		t.Fatal(err)
	}
	other, err := RandomToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 43 || token == other || !VerifyToken(token, TokenHash(token)) || VerifyToken(other, TokenHash(token)) {
		t.Fatal("token generation or verification")
	}
	csrf := CSRFToken(token)
	if len(csrf) != 43 || csrf == token || csrf != CSRFToken(token) || csrf == CSRFToken(other) {
		t.Fatal("CSRF domain separation")
	}
}
