package utils

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenRoundTrip(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
	token, err := GenerateToken(7)
	if err != nil {
		t.Fatal(err)
	}
	id, err := ParseToken(token)
	if err != nil || id != 7 {
		t.Fatalf("got id=%d err=%v", id, err)
	}
}

func TestParseTokenRejectsOldPublicSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
	forged, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": 1, "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("rahasia-negara-kuma-blog-2026"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseToken(forged); err == nil {
		t.Fatal("token dari secret lama harusnya ditolak")
	}
}

func TestSecretRequired(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	if CheckSecret() == nil {
		t.Fatal("JWT_SECRET kosong harusnya error")
	}
	if _, err := GenerateToken(1); err == nil {
		t.Fatal("GenerateToken harusnya error tanpa secret")
	}
}
