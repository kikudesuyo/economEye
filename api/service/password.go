package service

import (
	"sync/atomic"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword は bcrypt のハッシュを返す
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPassword は照合する。ハッシュが '!' (パスワード未設定) など不正なら false
func VerifyPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash は起動時に 1 回だけ作る照合用のハッシュ (ログイン時に毎回作らない)
var dummyHash = mustDummyHash()

func mustDummyHash() string {
	h, err := HashPassword("dummy-password")
	if err != nil {
		panic("generate dummy bcrypt hash: " + err.Error())
	}
	return h
}

// dummyVerifyCount はダミー照合の回数 (テストで、照合が行われたことを確かめる)
var dummyVerifyCount atomic.Int64

// verifyDummy はユーザーが存在しないときや、ハッシュが bcrypt 形式でないときも
// 同じ時間をかけるための照合 (メールの有無を時間で漏らさない)
func verifyDummy(password string) {
	dummyVerifyCount.Add(1)
	_ = VerifyPassword(password, dummyHash)
}

// isBcryptHash は bcrypt 形式のハッシュか ('!' などパスワード未設定の値は false)
func isBcryptHash(hash string) bool {
	_, err := bcrypt.Cost([]byte(hash))
	return err == nil
}
