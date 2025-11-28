// internal/auth/domain/repository.go
package domain

import (
	"context"
)

type UserRepo interface {
	FindByName(ctx context.Context, name string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id UserID) (*User, error)
	Create(ctx context.Context, u *User) error
	Update(ctx context.Context, u *User) error
}

type EmailVerificationRepo interface {
	Create(ctx context.Context, ev *EmailVerification) error
	FindByToken(ctx context.Context, tok string) (*EmailVerification, error)
	MarkUsed(ctx context.Context, ev *EmailVerification) error
}
