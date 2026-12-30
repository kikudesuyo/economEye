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
		{"condition 空は used", func(r *PostItemRequest) { r.Condition = "" }, false},
		{"jan_code 空", func(r *PostItemRequest) { r.JanCode = "" }, false},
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

func TestInputLengthAndNUL(t *testing.T) {
	longLocal := strings.Repeat("a", 254-len("@b.c"))
	email254 := longLocal + "@b.c"
	if len(email254) != 254 {
		t.Fatalf("len = %d", len(email254))
	}
	signup := func(email, pw string) error {
		r := PostSignupRequest{Email: email, Password: pw}
		return r.ValidateAndParse()
	}
	if err := signup(email254, "abcdef"); err != nil {
		t.Fatalf("254 chars rejected: %v", err)
	}
	for name, err := range map[string]error{
		"signup メール 255 文字": signup("a"+email254, "abcdef"),
		"signup メールに NUL":   signup("a\x00@b.c", "abcdef"),
		"signup パスワードに NUL": signup("a@b.c", "abc\x00def"),
	} {
		if !xerror.Is(err, xerror.CodeInvalidInput) {
			t.Errorf("%s: %v", name, err)
		}
	}

	login := func(email, pw string) error {
		r := PostLoginRequest{Email: email, Password: pw}
		return r.ValidateAndParse()
	}
	if err := login("nobody", "x"); err != nil {
		t.Fatalf("login は形式を検証しない: %v", err)
	}
	for name, err := range map[string]error{
		"login メール 255 文字": login("a"+email254, "x"),
		"login メールに NUL":   login("a\x00@b.c", "x"),
		"login パスワードに NUL": login("a@b.c", "x\x00"),
	} {
		if !xerror.Is(err, xerror.CodeInvalidInput) {
			t.Errorf("%s: %v", name, err)
		}
	}

	// item_name は rune 数で 200 まで (日本語 200 文字は 600 バイトだが通る)
	post := func(name string) error {
		r := PostItemRequest{JanCode: "4901234567894", ItemName: name, Condition: "new"}
		return r.ValidateAndParse()
	}
	patch := func(name string) error {
		r := PatchItemRequest{ItemName: name}
		return r.ValidateAndParse()
	}
	for name, f := range map[string]func(string) error{"post": post, "patch": patch} {
		if err := f(strings.Repeat("あ", 200)); err != nil {
			t.Errorf("%s 200 文字: %v", name, err)
		}
		if err := f(" " + strings.Repeat("a", 200) + " "); err != nil {
			t.Errorf("%s trim 後 200 文字: %v", name, err)
		}
		for label, v := range map[string]string{"201 文字": strings.Repeat("あ", 201), "NUL": "a\x00b"} {
			if err := f(v); !xerror.Is(err, xerror.CodeInvalidInput) {
				t.Errorf("%s %s: %v", name, label, err)
			}
		}
	}
	for _, r := range []PostItemRequest{
		{JanCode: "490123456789\x00", ItemName: "n", Condition: "new"},
		{JanCode: "4901234567894", ItemName: "n", Condition: "new\x00"},
	} {
		if err := r.ValidateAndParse(); !xerror.Is(err, xerror.CodeInvalidInput) {
			t.Errorf("%+v: %v", r, err)
		}
	}
}
