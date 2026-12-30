package service

import (
	"sync"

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

var (
	dummyHashOnce sync.Once
	dummyHash     string
)

// verifyDummy はユーザーが存在しないときも同じ時間をかけるための照合 (メールの有無を時間で漏らさない)
func verifyDummy(password string) {
	dummyHashOnce.Do(func() {
		dummyHash, _ = HashPassword("dummy-password")
	})
	_ = VerifyPassword(password, dummyHash)
}
