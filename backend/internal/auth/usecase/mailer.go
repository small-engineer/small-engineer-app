// internal/auth/usecase/mailer.go
package usecase

type Mailer interface {
	SendVerificationMail(to, url string) error
}
