package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenRoundTrip(t *testing.T) {
	now := time.Now()
	tok, err := IssueToken("user-1", "secret", now)
	if err != nil {
		t.Fatal(err)
	}
	id, err := ParseToken(tok, "secret", now.Add(time.Hour))
	if err != nil || id != "user-1" {
		t.Fatalf("got %q %v", id, err)
	}
}

func TestTokenRejects(t *testing.T) {
	now := time.Now()
	tok, _ := IssueToken("user-1", "secret", now)

	if _, err := ParseToken(tok, "other", now); err == nil {
		t.Error("wrong secret accepted")
	}
	if _, err := ParseToken(tok, "secret", now.Add(TokenTTL+time.Minute)); err == nil {
		t.Error("expired token accepted")
	}
	if _, err := ParseToken(tok, "secret", now.Add(TokenTTL-time.Minute)); err != nil {
		t.Errorf("valid token rejected: %v", err)
	}
	if _, err := ParseToken("", "secret", now); err == nil {
		t.Error("empty token accepted")
	}
	if _, err := ParseToken("a.b.c", "secret", now); err == nil {
		t.Error("garbage accepted")
	}
	if _, err := ParseToken(tok, "", now); err == nil {
		t.Error("empty secret accepted")
	}

	// alg=none
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject: "user-1", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := ParseToken(none, "secret", now); err == nil {
		t.Error("alg none accepted")
	}
	// HS512 は受けない
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.RegisteredClaims{
		Subject: "user-1", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString([]byte("secret"))
	if _, err := ParseToken(hs512, "secret", now); err == nil {
		t.Error("HS512 accepted")
	}
	// 期限なし
	noExp, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "user-1"}).SignedString([]byte("secret"))
	if _, err := ParseToken(noExp, "secret", now); err == nil {
		t.Error("token without exp accepted")
	}
	// sub なし
	noSub, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString([]byte("secret"))
	if _, err := ParseToken(noSub, "secret", now); err == nil {
		t.Error("token without sub accepted")
	}
}

func TestIssueTokenEmptySecret(t *testing.T) {
	if _, err := IssueToken("u", "", time.Now()); err == nil {
		t.Fatal("empty secret accepted")
	}
}
