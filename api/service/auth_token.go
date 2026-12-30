package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// TokenTTL はセッション (Cookie と JWT) の有効期間
	TokenTTL = 30 * 24 * time.Hour
	// CookieName はセッション Cookie の名前
	CookieName = "economeye_session"
)

var ErrInvalidToken = errors.New("invalid token")

// IssueToken は HS256 の JWT (sub = ユーザー ID、有効 30 日) を発行する
func IssueToken(userID, secret string, now time.Time) (string, error) {
	if secret == "" {
		return "", errors.New("jwt secret is empty")
	}
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseToken は JWT を検証してユーザー ID を返す。署名、期限、アルゴリズム (HS256 のみ) を見る
func ParseToken(token, secret string, now time.Time) (string, error) {
	if secret == "" || token == "" {
		return "", ErrInvalidToken
	}
	var claims jwt.RegisteredClaims
	parsed, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (interface{}, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return now }),
	)
	if err != nil || !parsed.Valid || claims.Subject == "" {
		return "", ErrInvalidToken
	}
	return claims.Subject, nil
}
