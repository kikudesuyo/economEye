package service

import (
	"context"
	"errors"
	"time"

	"github.com/kikudesuyo/economEye/api/entity"
	"github.com/kikudesuyo/economEye/api/library"
	"github.com/kikudesuyo/economEye/api/repository"
	"github.com/kikudesuyo/economEye/api/xerror"
)

// AuthResult はログイン成功時の結果。Token は Cookie にだけ載せる
type AuthResult struct {
	Email string
	Token string
}

func issueToken(userID string) (string, error) {
	token, err := IssueToken(userID, library.Env("JWT_SECRET"), time.Now())
	if err != nil {
		return "", xerror.UnknownServerErr(err)
	}
	return token, nil
}

func Signup(ctx context.Context, req *entity.PostSignupRequest) (*AuthResult, error) {
	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, xerror.UnknownLibraryErr(err)
	}
	user := &entity.User{Email: req.Email, PasswordHash: hash}
	if err := repository.CreateUser(library.GetDB(ctx), user); err != nil {
		if xerror.Is(err, xerror.CodeDBDuplicateEntry) {
			return nil, xerror.EmailTakenErr()
		}
		return nil, err
	}
	token, err := issueToken(user.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResult{Email: user.Email, Token: token}, nil
}

func Login(ctx context.Context, req *entity.PostLoginRequest) (*AuthResult, error) {
	user, err := repository.GetUserByEmail(library.GetDB(ctx), req.Email)
	if err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			verifyDummy(req.Password)
			return nil, xerror.InvalidCredentialsErr()
		}
		return nil, err
	}
	if !isBcryptHash(user.PasswordHash) {
		// パスワード未設定 (移行ユーザー) でも bcrypt 1 回分の時間をかける
		verifyDummy(req.Password)
		return nil, xerror.InvalidCredentialsErr()
	}
	if !VerifyPassword(req.Password, user.PasswordHash) {
		return nil, xerror.InvalidCredentialsErr()
	}
	token, err := issueToken(user.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResult{Email: user.Email, Token: token}, nil
}

// GetMe はログイン中のユーザーを返す。ユーザーが消えていたら unauthorized
func GetMe(ctx context.Context, userID string) (*entity.AuthResponse, error) {
	user, err := repository.GetUserByID(library.GetDB(ctx), userID)
	if err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			return nil, xerror.UnauthorizedErr(errors.New("user not found"))
		}
		return nil, err
	}
	return &entity.AuthResponse{Email: user.Email}, nil
}
