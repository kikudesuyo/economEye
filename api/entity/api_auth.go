package entity

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/kikudesuyo/economEye/api/xerror"
)

const (
	minPasswordLen = 6
	// bcrypt が扱えるのは 72 バイトまで
	maxPasswordBytes = 72
	// RFC 5321 のメールアドレスの上限
	maxEmailLen = 254
)

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// PostSignupRequest は POST /api/auth/signup
type PostSignupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *PostSignupRequest) ValidateAndParse() error {
	if hasNUL(r.Email, r.Password) {
		return xerror.InvalidInputErr(errors.New("NUL character"))
	}
	r.Email = NormalizeEmail(r.Email)
	if utf8.RuneCountInString(r.Email) > maxEmailLen {
		return xerror.InvalidInputErr(errors.New("email too long"))
	}
	if !emailRe.MatchString(r.Email) {
		return xerror.InvalidInputErr(errors.New("email format"))
	}
	if utf8.RuneCountInString(r.Password) < minPasswordLen {
		return xerror.InvalidInputErr(errors.New("password too short"))
	}
	if len(r.Password) > maxPasswordBytes {
		return xerror.InvalidInputErr(errors.New("password too long"))
	}
	return nil
}

// PostLoginRequest は POST /api/auth/login。形式の検証はせず、照合に失敗したら invalid_credentials
// (DB まで届けない NUL と長大なメールだけは invalid_input)
type PostLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *PostLoginRequest) ValidateAndParse() error {
	if hasNUL(r.Email, r.Password) {
		return xerror.InvalidInputErr(errors.New("NUL character"))
	}
	r.Email = NormalizeEmail(r.Email)
	if utf8.RuneCountInString(r.Email) > maxEmailLen {
		return xerror.InvalidInputErr(errors.New("email too long"))
	}
	return nil
}

// hasNUL は NUL 文字 (PostgreSQL は text に入れられない) を含むか
func hasNUL(values ...string) bool {
	for _, v := range values {
		if strings.ContainsRune(v, 0) {
			return true
		}
	}
	return false
}

func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// AuthResponse は signup / login / me の data
type AuthResponse struct {
	Email string `json:"email"`
}
