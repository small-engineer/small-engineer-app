// internal/auth/adapter/repo/email_verification_repo_mysql.go
package repo

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"github.com/small-engineer/go-page/web/internal/auth/domain"
)

type emailVerificationRepo struct {
	db *sql.DB
}

func NewEmailVerificationRepo(db *sql.DB) domain.EmailVerificationRepo {
	return &emailVerificationRepo{
		db: db,
	}
}

func newEmailVerificationID() (domain.EmailVerificationID, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return domain.EmailVerificationID(hex.EncodeToString(b)), nil
}

func (r *emailVerificationRepo) Create(ctx context.Context, ev *domain.EmailVerification) error {
	if ev.ID == "" {
		id, err := newEmailVerificationID()
		if err != nil {
			return err
		}
		ev.ID = id
	}
	_, err := r.db.ExecContext(ctx, "INSERT INTO email_verifications (id, user_id, email, token, expires_at, used_at) VALUES (?, ?, ?, ?, ?, ?)", ev.ID, ev.UserID, ev.Email, ev.Token, ev.ExpiresAt, ev.UsedAt)
	return err
}

func (r *emailVerificationRepo) FindByToken(ctx context.Context, tok string) (*domain.EmailVerification, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, user_id, email, token, expires_at, used_at FROM email_verifications WHERE token = ?", tok)
	var ev domain.EmailVerification
	var usedAt sql.NullTime
	err := row.Scan(&ev.ID, &ev.UserID, &ev.Email, &ev.Token, &ev.ExpiresAt, &usedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if usedAt.Valid {
		t := usedAt.Time
		ev.UsedAt = &t
	}
	return &ev, nil
}

func (r *emailVerificationRepo) MarkUsed(ctx context.Context, ev *domain.EmailVerification) error {
	now := time.Now()
	ev.UsedAt = &now
	_, err := r.db.ExecContext(ctx, "UPDATE email_verifications SET used_at = ? WHERE id = ?", ev.UsedAt, ev.ID)
	return err
}
