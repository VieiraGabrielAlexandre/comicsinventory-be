package security

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthJWT struct {
	secret []byte
	issuer string
	ttl    int64 // segundos
}

func NewAuthJWT(secret, issuer string, ttlSeconds int64) *AuthJWT {
	return &AuthJWT{
		secret: []byte(secret),
		issuer: issuer,
		ttl:    ttlSeconds,
	}
}

// Issue emite um JWT HS256 com claims padrão + extras.
func (a *AuthJWT) Issue(extra map[string]any) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"iss": a.issuer,
		"iat": now.Unix(),
		"nbf": now.Unix(),
		"exp": now.Add(time.Duration(a.ttl) * time.Second).Unix(),
	}

	// merge extras
	for k, v := range extra {
		claims[k] = v
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.secret)
}

// Verify decodifica e valida um JWT.
// retorna claims se válido, erro caso inválido/expirado.
func (a *AuthJWT) Verify(tokenStr string) (map[string]any, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return a.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

// GetTTL retorna expiração configurada (em segundos).
func (a *AuthJWT) GetTTL() int64 {
	return a.ttl
}
