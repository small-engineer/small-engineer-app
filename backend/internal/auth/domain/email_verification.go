// internal/auth/domain/email_verification.go
package domain

import "time"

type EmailVerificationID string

type EmailVerification struct {
	ID        EmailVerificationID
	UserID    UserID
	Email     string
	Token     string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

func (e *EmailVerification) IsExpired(t time.Time) bool {
	return !e.ExpiresAt.After(t)
}

func (e *EmailVerification) IsUsed() bool {
	return e.UsedAt != nil
}
