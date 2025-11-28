// internal/auth/domain/user.go
package domain

type UserID string

type UserStatus string

const (
	UserStatusPending  UserStatus = "pending"
	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"
)

type User struct {
	ID           UserID
	Name         string
	Email        string
	PasswordHash string
	Status       UserStatus
}
