package library

import "os"

// Env は環境変数を返す。使う変数は DATABASE_URL, JWT_SECRET, YAHOO_CLIENT_ID (と Cloud Run の PORT) だけ
func Env(name string) string {
	return os.Getenv(name)
}
