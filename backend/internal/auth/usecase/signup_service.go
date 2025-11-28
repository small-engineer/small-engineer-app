// internal/auth/usecase/signup_service.go
package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/small-engineer/go-page/web/internal/auth/domain"
)

type SignupSvc interface {
	Request(ctx context.Context, email string) error
	Complete(ctx context.Context, tok, name, pass string) (*domain.User, string, error)
}

type signupSvc struct {
	ur   domain.UserRepo
	er   domain.EmailVerificationRepo
	tok  TokenSvc
	m    Mailer
	base string
}

func NewSignupSvc(ur domain.UserRepo, er domain.EmailVerificationRepo, tok TokenSvc, m Mailer, verifyBase string) SignupSvc {
	return &signupSvc{
		ur:   ur,
		er:   er,
		tok:  tok,
		m:    m,
		base: strings.TrimRight(verifyBase, "/"),
	}
}

func (s *signupSvc) Request(ctx context.Context, email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return errors.New("email required")
	}
	if !strings.Contains(email, "@") {
		return errors.New("invalid email")
	}
	if s.base == "" {
		return errors.New("verify base not set")
	}

	u, err := s.ur.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if u != nil && u.Status == domain.UserStatusActive {
		return ErrEmailExists
	}
	if u == nil {
		u = &domain.User{
			Email:        email,
			Status:       domain.UserStatusPending,
			Name:         "",
			PasswordHash: "",
		}
		err = s.ur.Create(ctx, u)
		if err != nil {
			return err
		}
	}

	b := make([]byte, 32)
	_, err = rand.Read(b)
	if err != nil {
		return err
	}
	tok := hex.EncodeToString(b)

	ev := &domain.EmailVerification{
		UserID:    u.ID,
		Email:     email,
		Token:     tok,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		UsedAt:    nil,
	}

	err = s.er.Create(ctx, ev)
	if err != nil {
		return err
	}

	uq := url.Values{}
	uq.Set("token", tok)
	verifyURL := s.base
	if strings.Contains(verifyURL, "?") {
		verifyURL = verifyURL + "&" + uq.Encode()
	} else {
		verifyURL = verifyURL + "?" + uq.Encode()
	}

	err = s.m.SendVerificationMail(email, verifyURL)
	if err != nil {
		return err
	}

	return nil
}

func (s *signupSvc) Complete(ctx context.Context, tok, name, pass string) (*domain.User, string, error) {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return nil, "", ErrTokenInvalid
	}
	ev, err := s.er.FindByToken(ctx, tok)
	if err != nil {
		return nil, "", err
	}
	if ev == nil {
		return nil, "", ErrTokenInvalid
	}
	now := time.Now()
	if ev.IsExpired(now) {
		return nil, "", ErrTokenExpired
	}
	if ev.IsUsed() {
		return nil, "", ErrTokenInvalid
	}

	u, err := s.ur.FindByID(ctx, ev.UserID)
	if err != nil {
		return nil, "", err
	}
	if u == nil {
		return nil, "", ErrTokenInvalid
	}

	ex, err := s.ur.FindByName(ctx, name)
	if err != nil {
		return nil, "", err
	}
	if ex != nil && ex.ID != u.ID {
		return nil, "", ErrUserExists
	}

	h, err := hashPass(pass)
	if err != nil {
		return nil, "", err
	}

	u.Name = name
	u.PasswordHash = h
	u.Status = domain.UserStatusActive

	err = s.ur.Update(ctx, u)
	if err != nil {
		return nil, "", err
	}

	err = s.er.MarkUsed(ctx, ev)
	if err != nil {
		return nil, "", err
	}

	tokStr, err := s.tok.Issue(u)
	if err != nil {
		return nil, "", err
	}

	return u, tokStr, nil
}
