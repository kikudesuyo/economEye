package service

import (
	"context"
	"testing"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestSignupLogin(t *testing.T) {
	setup(t)
	t.Setenv("JWT_SECRET", "test-secret")
	ctx := context.Background()

	res, err := Signup(ctx, &entity.PostSignupRequest{Email: "a@example.com", Password: "password1"})
	if err != nil {
		t.Fatal(err)
	}
	uid, err := ParseToken(res.Token, "test-secret", time.Now())
	if err != nil || uid == "" {
		t.Fatalf("token: %v", err)
	}

	// 同じメールは email_taken
	_, err = Signup(ctx, &entity.PostSignupRequest{Email: "a@example.com", Password: "password2"})
	if !xerror.Is(err, xerror.CodeEmailTaken) {
		t.Fatalf("dup: %v", err)
	}

	if _, err := Login(ctx, &entity.PostLoginRequest{Email: "a@example.com", Password: "password1"}); err != nil {
		t.Fatalf("login: %v", err)
	}
	for _, c := range []entity.PostLoginRequest{
		{Email: "a@example.com", Password: "wrong-password"},
		{Email: "nobody@example.com", Password: "password1"},
		{Email: "", Password: ""},
	} {
		if _, err := Login(ctx, &c); !xerror.Is(err, xerror.CodeInvalidCredentials) {
			t.Fatalf("login %+v: %v", c, err)
		}
	}

	me, err := GetMe(ctx, uid)
	if err != nil || me.Email != "a@example.com" {
		t.Fatalf("me: %v %v", me, err)
	}
	if _, err := GetMe(ctx, "00000000-0000-0000-0000-000000000000"); !xerror.Is(err, xerror.CodeUnauthorized) {
		t.Fatalf("me unknown: %v", err)
	}
}

func TestLoginMigratedUserWithoutPassword(t *testing.T) {
	db, _ := setup(t)
	t.Setenv("JWT_SECRET", "test-secret")
	newUser(t, db, "old@example.com") // password_hash = '!'
	for _, pw := range []string{"!", "", "anything"} {
		_, err := Login(context.Background(), &entity.PostLoginRequest{Email: "old@example.com", Password: pw})
		if !xerror.Is(err, xerror.CodeInvalidCredentials) {
			t.Fatalf("pw %q: %v", pw, err)
		}
	}
}
