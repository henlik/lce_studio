// Package auth contains credential and opaque-token primitives for local accounts.
package auth

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	RoleAdmin          = "admin"
	RoleEngineer       = "engineer"
	RoleViewer         = "viewer"
	PasswordIterations = 600000
)

// DummyPasswordHash has the same work factor as real credentials. Missing users
// still perform a full derivation, without creating or retaining a credential.
const DummyPasswordHash = "pbkdf2-sha256$600000$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

var ErrValidation = errors.New("invalid account input")

func ValidRole(role string) bool {
	return role == RoleAdmin || role == RoleEngineer || role == RoleViewer
}

func NormalizeUsername(username string) string { return strings.ToLower(strings.TrimSpace(username)) }

func ValidateUsername(username string) error {
	if len(username) < 3 || len(username) > 64 {
		return fmt.Errorf("%w: username must contain 3 to 64 letters, digits, dots, underscores or hyphens", ErrValidation)
	}
	for _, c := range username {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-') {
			return fmt.Errorf("%w: username must contain 3 to 64 letters, digits, dots, underscores or hyphens", ErrValidation)
		}
	}
	return nil
}

// Passwords are never trimmed or normalized. Spaces and Unicode are meaningful.
func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if !utf8.ValidString(password) || n < 15 || n > 128 {
		return fmt.Errorf("%w: password must contain 15 to 128 characters", ErrValidation)
	}
	return nil
}

func HashPassword(password string) (string, error) {
	if err := ValidatePassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, 32)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, PasswordIterations, 32)
	if err != nil {
		return "", err
	}
	return "pbkdf2-sha256$" + strconv.Itoa(PasswordIterations) + "$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

func VerifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" || len(password) > 512 {
		return false
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil || n < PasswordIterations || n > 2000000 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(salt) != 32 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(expected) != 32 {
		return false
	}
	actual, err := pbkdf2.Key(sha256.New, password, salt, n, 32)
	return err == nil && subtle.ConstantTimeCompare(actual, expected) == 1
}

func RandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func VerifyToken(token, digest string) bool {
	return subtle.ConstantTimeCompare([]byte(TokenHash(token)), []byte(digest)) == 1
}

// CSRFToken survives reloads and multiple tabs without storing a raw secret in
// PostgreSQL. Domain separation keeps it independent from the session identifier.
func CSRFToken(sessionToken string) string {
	m := hmac.New(sha256.New, []byte(sessionToken))
	_, _ = m.Write([]byte("lce-studio-csrf-v1"))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
