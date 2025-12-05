package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Name   string
	UserID string
	Roles  []string
	Dept   string
	Attrs  map[string]string
	jwt.RegisteredClaims
}

func Sign(secret, issuer string, expiry time.Duration, c Claims) (string, error) {
	c.RegisteredClaims = jwt.RegisteredClaims{
		Issuer:    issuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Subject:   c.UserID,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return t.SignedString([]byte(secret))
}

func Parse(secret string, token string) (*Claims, error) {
	p, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if c, ok := p.Claims.(*Claims); ok && p.Valid {
		return c, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}
