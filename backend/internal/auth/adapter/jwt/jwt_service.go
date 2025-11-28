// internal/auth/adapter/jwt/jwt_service.go
package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/small-engineer/go-page/web/internal/auth/domain"
	"github.com/small-engineer/go-page/web/internal/auth/usecase"
)

type jwtTokenSvc struct {
	key []byte
	ttl time.Duration
}

type jwtClaims struct {
	Sub  string `json:"sub"`
	Name string `json:"name"`
	jwt.RegisteredClaims
}

func NewJWTTokenSvc(secret string, ttl time.Duration) usecase.TokenSvc {
	return &jwtTokenSvc{
		key: []byte(secret),
		ttl: ttl,
	}
}

func (s *jwtTokenSvc) Issue(u *domain.User) (string, error) {
	exp := time.Now().Add(s.ttl)
	cl := jwtClaims{
		Sub:  string(u.ID),
		Name: u.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			Subject:   string(u.ID),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, cl)
	v, err := tok.SignedString(s.key)
	if err != nil {
		return "", err
	}
	return v, nil
}

func (s *jwtTokenSvc) Parse(tok string) (*usecase.TokenClaims, error) {
	p, err := jwt.ParseWithClaims(tok, &jwtClaims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Method.Alg())
		}
		return s.key, nil
	})
	if err != nil {
		return nil, err
	}
	cl, ok := p.Claims.(*jwtClaims)
	if !ok || !p.Valid {
		return nil, errors.New("invalid token")
	}
	return &usecase.TokenClaims{
		UserID: domain.UserID(cl.Sub),
		Name:   cl.Name,
	}, nil
}
