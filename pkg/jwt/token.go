package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
)

type Claims struct {
	UserID           uuid.UUID `json:"user_id"`
	Email            string    `json:"email"`
	Username         string    `json:"username"`
	IdentityProvider string    `json:"identity_provider"`
	ExternalSubject  string    `json:"external_subject"`
	TokenType        string    `json:"token_type"`
	jwt.RegisteredClaims
}

func GenerateToken(user model.User, tokenType string, secret string, issuer string, ttl time.Duration) (token string, expiresAt time.Time, jti string, err error) {
	now := time.Now()
	expiresAt = now.Add(ttl)
	jti = uuid.NewString()

	claims := Claims{
		UserID:           user.ID,
		Email:            user.Email,
		Username:         user.Username,
		IdentityProvider: user.IdentityProvider,
		ExternalSubject:  stringValue(user.ExternalSubject),
		TokenType:        tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Issuer:    issuer,
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	signed := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = signed.SignedString([]byte(secret))
	return token, expiresAt, jti, err
}

func ParseToken(tokenString string, secret string, issuer string) (*Claims, error) {
	options := []jwt.ParserOption{jwt.WithExpirationRequired()}
	if issuer != "" {
		options = append(options, jwt.WithIssuer(issuer))
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, options...)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
