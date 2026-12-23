package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type verifier struct {
	secret   []byte
	issuer   string
	audience string
}

func NewAuth(secret, issuer, audience string) (gin.HandlerFunc, error) {
	if len(secret) < 32 {
		return nil, fmt.Errorf("JWT secret must be at least 32 bytes")
	}
	if issuer == "" || audience == "" {
		return nil, fmt.Errorf("JWT issuer and audience are required")
	}

	v := &verifier{
		secret:   []byte(secret),
		issuer:   issuer,
		audience: audience,
	}

	return v.middleware, nil
}

func (v *verifier) verify(raw string) (int, error) {
	claims := &jwt.RegisteredClaims{}

	parsed, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return v.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	if parsed == nil || !parsed.Valid {
		return 0, jwt.ErrTokenInvalidClaims
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil || userID <= 0 {
		return 0, fmt.Errorf("invalid token subject")
	}

	return userID, nil
}

func (v *verifier) middleware(c *gin.Context) {
	const prefix = "Bearer "
	header := c.GetHeader("Authorization")

	if len(header) < len(prefix) ||
		!strings.EqualFold(header[:len(prefix)], prefix) {
		unauthorized(c)
		return
	}

	raw := strings.TrimSpace(header[len(prefix):])
	if raw == "" {
		unauthorized(c)
		return
	}

	userID, err := v.verify(raw)
	if err != nil {
		unauthorized(c)
		return
	}

	c.Set("user_id", userID)
	c.Next()
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"error": "unauthorized",
	})
}
