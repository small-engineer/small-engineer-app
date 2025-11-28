// internal/auth/usecase/login_service.go
package usecase

import (
	"context"
	"strings"

	"github.com/small-engineer/go-page/web/internal/auth/domain"
)

type LoginSvc interface {
	Login(ctx context.Context, login, pass string) (*domain.User, string, error)
}

type loginSvc struct {
	ur  domain.UserRepo
	tok TokenSvc
}

func NewLoginSvc(ur domain.UserRepo, tok TokenSvc) LoginSvc {
	return &loginSvc{
		ur:  ur,
		tok: tok,
	}
}

func (s *loginSvc) Login(ctx context.Context, login, pass string) (*domain.User, string, error) {
	login = strings.TrimSpace(login)
	if login == "" || pass == "" {
		return nil, "", ErrInvalidCred
	}

	u, err := s.ur.FindByName(ctx, login)
	if err != nil {
		return nil, "", err
	}
	if u == nil {
		u, err = s.ur.FindByEmail(ctx, login)
		if err != nil {
			return nil, "", err
		}
	}
	if u == nil {
		return nil, "", ErrInvalidCred
	}
	if u.Status != domain.UserStatusActive {
		return nil, "", ErrInvalidCred
	}

	ok, err := verifyPass(pass, u.PasswordHash)
	if err != nil || !ok {
		return nil, "", ErrInvalidCred
	}

	tok, err := s.tok.Issue(u)
	if err != nil {
		return nil, "", err
	}

	return u, tok, nil
}
