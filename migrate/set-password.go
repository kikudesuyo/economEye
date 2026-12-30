//go:build ignore

// 使い方: DATABASE_URL=... go run set-password.go user@example.com
// パスワードは非表示で 2 回入力する。bcrypt (cost 10) で users.password_hash を更新する。
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) != 2 || os.Getenv("DATABASE_URL") == "" {
		fmt.Fprintln(os.Stderr, "使い方: DATABASE_URL=... go run set-password.go <メール>")
		os.Exit(2)
	}
	email := strings.ToLower(strings.TrimSpace(os.Args[1]))
	read := func(p string) []byte {
		fmt.Fprint(os.Stderr, p)
		b, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "入力に失敗しました (端末で実行してください)")
			os.Exit(1)
		}
		return b
	}
	p1 := read("新しいパスワード: ")
	p2 := read("もう一度: ")
	if !bytes.Equal(p1, p2) || len(p1) == 0 {
		fmt.Fprintln(os.Stderr, "一致しないか空です")
		os.Exit(1)
	}
	if len(p1) > 72 {
		fmt.Fprintln(os.Stderr, "72 バイトまでです")
		os.Exit(1)
	}
	h, err := bcrypt.GenerateFromPassword(p1, 10)
	if err != nil {
		os.Exit(1)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "DB に接続できません")
		os.Exit(1)
	}
	defer conn.Close(ctx)
	ct, err := conn.Exec(ctx, `UPDATE users SET password_hash=$1 WHERE email=$2`, string(h), email)
	if err != nil || ct.RowsAffected() != 1 {
		fmt.Fprintln(os.Stderr, "更新できませんでした (メールが見つからない)")
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "更新しました")
}
