package auth_test

import (
	"github.com/golang-jwt/jwt/v5"
	"task-manager/backend-go/internal/auth"
	"testing"
	"time"
)

func TestJWT(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-only-secret-with-at-least-32-characters")
	token, err := auth.GenerateJWT(123)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := auth.ParseToken(token); err != nil || id != 123 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	for _, raw := range []string{"bad", token + "a"} {
		if _, err := auth.ParseToken(raw); err == nil {
			t.Fatal("accepted invalid token")
		}
	}
	expired, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": 123, "exp": time.Now().Add(-time.Hour).Unix()}).SignedString([]byte("test-only-secret-with-at-least-32-characters"))
	if _, err := auth.ParseToken(expired); err == nil {
		t.Fatal("accepted expired token")
	}
	noExp, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": 123}).SignedString([]byte("test-only-secret-with-at-least-32-characters"))
	if _, err := auth.ParseToken(noExp); err == nil {
		t.Fatal("accepted token without expiration")
	}
	t.Setenv("JWT_SECRET", "")
	if _, err := auth.GenerateJWT(1); err == nil {
		t.Fatal("accepted missing secret")
	}
}
