// internal/auth/adapter/mail/ses_mailer.go
package mail

import (
	"fmt"
	"net/smtp"
	"os"

	"github.com/small-engineer/go-page/web/internal/auth/usecase"
)

type sesMailer struct {
	host string
	port string
	user string
	pass string
	from string
}

func NewSESMailer() usecase.Mailer {
	return &sesMailer{
		host: os.Getenv("SES_SMTP_HOST"),
		port: os.Getenv("SES_SMTP_PORT"),
		user: os.Getenv("SES_SMTP_USER"),
		pass: os.Getenv("SES_SMTP_PASS"),
		from: os.Getenv("SES_FROM"),
	}
}

func (m *sesMailer) SendVerificationMail(to, url string) error {
	if m.host == "" || m.port == "" || m.user == "" || m.pass == "" || m.from == "" {
		return fmt.Errorf("smtp env not set")
	}

	subj := "ユーザー登録のご案内"
	body := fmt.Sprintf("以下のURLを開いてユーザー名の設定とユーザー登録を完了してください。\n\n%s\n\nこのリンクは1時間で期限切れになります。", url)

	addr := m.host + ":" + m.port
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)

	hdr := ""
	hdr += "From: " + m.from + "\r\n"
	hdr += "To: " + to + "\r\n"
	hdr += "Subject: " + subj + "\r\n"
	hdr += "MIME-Version: 1.0\r\n"
	hdr += "Content-Type: text/plain; charset=UTF-8\r\n"
	hdr += "\r\n"

	msg := hdr + body

	err := smtp.SendMail(addr, auth, m.from, []string{to}, []byte(msg))
	if err != nil {
		return fmt.Errorf("smtp send failed: %w", err)
	}

	return nil
}
