// internal/auth/adapter/repo/user_repo_mysql.go
package repo

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"

	"github.com/small-engineer/go-page/web/internal/auth/domain"
)

type userRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) domain.UserRepo {
	return &userRepo{
		db: db,
	}
}

func newUserID() (domain.UserID, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return domain.UserID(hex.EncodeToString(b)), nil
}

func (r *userRepo) FindByName(ctx context.Context, name string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, name, email, password_hash, status FROM users WHERE name = ?", name)
	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, name, email, password_hash, status FROM users WHERE email = ?", email)
	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByID(ctx context.Context, id domain.UserID) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, name, email, password_hash, status FROM users WHERE id = ?", id)
	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	if u.ID == "" {
		id, err := newUserID()
		if err != nil {
			return err
		}
		u.ID = id
	}
	if u.Status == "" {
		u.Status = domain.UserStatusPending
	}
	_, err := r.db.ExecContext(ctx, "INSERT INTO users (id, name, email, password_hash, status) VALUES (?, ?, ?, ?, ?)", u.ID, u.Name, u.Email, u.PasswordHash, u.Status)
	return err
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET name = ?, email = ?, password_hash = ?, status = ? WHERE id = ?", u.Name, u.Email, u.PasswordHash, u.Status, u.ID)
	return err
}
