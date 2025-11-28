// internal/auth/usecase/token_service.go
package usecase

import "github.com/small-engineer/go-page/web/internal/auth/domain"

type TokenClaims struct {
	UserID domain.UserID
	Name   string
}

type TokenSvc interface {
	Issue(u *domain.User) (string, error)
	Parse(tok string) (*TokenClaims, error)
}
