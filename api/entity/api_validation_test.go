package entity

import (
	"strings"
	"testing"

	"github.com/kikudesuyo/economEye/api/xerror"
)

func TestPostSignupRequestValidate(t *testing.T) {
	cases := []struct {
		name     string
		in       PostSignupRequest
		wantErr  bool
		wantMail string
	}{
		{"ok と正規化", PostSignupRequest{Email: "  Foo@Example.COM ", Password: "abcdef"}, false, "foo@example.com"},
		{"ドメインに点なし", PostSignupRequest{Email: "a@b", Password: "abcdef"}, true, ""},
		{"@なし", PostSignupRequest{Email: "ab.com", Password: "abcdef"}, true, ""},
		{"空白を含む", PostSignupRequest{Email: "a b@c.d", Password: "abcdef"}, true, ""},
		{"空", PostSignupRequest{}, true, ""},
		{"パスワード5文字", PostSignupRequest{Email: "a@b.c", Password: "abcde"}, true, ""},
		{"パスワード6文字", PostSignupRequest{Email: "a@b.c", Password: "abcdef"}, false, "a@b.c"},
		{"日本語6文字 (72バイト以内)", PostSignupRequest{Email: "a@b.c", Password: "あいうえおか"}, false, "a@b.c"},
		{"72バイト超", PostSignupRequest{Email: "a@b.c", Password: strings.Repeat("a", 73)}, true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.in.ValidateAndParse()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if err != nil && !xerror.Is(err, xerror.CodeInvalidInput) {
				t.Fatalf("code = %s", xerror.GetStringCode(err))
			}
			if err == nil && c.in.Email != c.wantMail {
				t.Fatalf("email = %q", c.in.Email)
			}
		})
	}
}

func TestPostItemRequestValidate(t *testing.T) {
	ok := PostItemRequest{JanCode: "4901234567894", ItemName: "  name ", Condition: "both"}
	cases := []struct {
		name    string
		mutate  func(r *PostItemRequest)
		wantErr bool
	}{
		{"ok", func(r *PostItemRequest) {}, false},
		{"12桁", func(r *PostItemRequest) { r.JanCode = "490123456789" }, true},
		{"14桁", func(r *PostItemRequest) { r.JanCode = "49012345678945" }, true},
		{"数字以外", func(r *PostItemRequest) { r.JanCode = "490123456789a" }, true},
		{"全角数字", func(r *PostItemRequest) { r.JanCode = "４９０１２３４５６７８９４" }, true},
		{"改行つき", func(r *PostItemRequest) { r.JanCode = "4901234567894\n" }, true},
		{"名前が空白だけ", func(r *PostItemRequest) { r.ItemName = " \t " }, true},
		{"condition 不正", func(r *PostItemRequest) { r.Condition = "refurbished" }, true},
		{"condition 空", func(r *PostItemRequest) { r.Condition = "" }, true},
		{"new", func(r *PostItemRequest) { r.Condition = "new" }, false},
		{"used", func(r *PostItemRequest) { r.Condition = "used" }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := ok
			c.mutate(&r)
			err := r.ValidateAndParse()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if err == nil && r.ItemName != strings.TrimSpace(r.ItemName) {
				t.Fatal("item_name not trimmed")
			}
		})
	}
}

func TestPatchItemRequestValidate(t *testing.T) {
	r := PatchItemRequest{ItemName: " x "}
	if err := r.ValidateAndParse(); err != nil || r.ItemName != "x" {
		t.Fatalf("got %v %q", err, r.ItemName)
	}
	r = PatchItemRequest{ItemName: "  "}
	if err := r.ValidateAndParse(); err == nil {
		t.Fatal("empty name accepted")
	}
}
