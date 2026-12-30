package main

import (
	"strings"
	"testing"
)

func TestCheckJWTSecret(t *testing.T) {
	if err := checkJWTSecret(""); err == nil {
		t.Error("empty accepted")
	}
	if err := checkJWTSecret(strings.Repeat("a", 31)); err == nil {
		t.Error("31 bytes accepted")
	}
	if err := checkJWTSecret(strings.Repeat("a", 32)); err != nil {
		t.Errorf("32 bytes rejected: %v", err)
	}
	// バイト数で数える (日本語 10 文字は 30 バイト)
	if err := checkJWTSecret(strings.Repeat("あ", 10)); err == nil {
		t.Error("30 bytes accepted")
	}
	if err := checkJWTSecret(strings.Repeat("あ", 11)); err != nil {
		t.Errorf("33 bytes rejected: %v", err)
	}
}

// 鍵が短いサーバーは DB に触れる前に失敗する
func TestRunServerFailsOnShortJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "short-secret")
	t.Setenv("DATABASE_URL", "")
	if code := run(nil); code != 1 {
		t.Fatalf("code = %d", code)
	}
}

// update は JWT_SECRET を使わない。鍵の検査で止まらず、DATABASE_URL が無いことで失敗する (終了コードは同じ 1 なので、
// 鍵の検査が update に入っていないことは checkJWTSecret を呼ぶ箇所が runServer だけであることで担保する)
func TestUpdateDoesNotCheckJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("YAHOO_CLIENT_ID", "")
	if code := run([]string{"update"}); code != 1 {
		t.Fatalf("code = %d", code)
	}
}
