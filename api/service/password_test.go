package service

import "testing"

func TestPassword(t *testing.T) {
	h, err := HashPassword("secret1")
	if err != nil {
		t.Fatal(err)
	}
	if h == "secret1" {
		t.Fatal("not hashed")
	}
	if !VerifyPassword("secret1", h) {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword("secret2", h) {
		t.Fatal("wrong password accepted")
	}
	// 移行ユーザー (パスワード未設定) はログインできない
	for _, bad := range []string{"!", "", "not-a-hash"} {
		if VerifyPassword("!", bad) || VerifyPassword("", bad) {
			t.Fatalf("hash %q accepted", bad)
		}
	}
}

func TestIsBcryptHash(t *testing.T) {
	h, _ := HashPassword("secret1")
	if !isBcryptHash(h) {
		t.Fatal("bcrypt hash rejected")
	}
	for _, bad := range []string{"!", "", "not-a-hash"} {
		if isBcryptHash(bad) {
			t.Fatalf("%q accepted", bad)
		}
	}
}
