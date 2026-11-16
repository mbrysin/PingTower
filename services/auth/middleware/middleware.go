package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type tokenVerifier interface {
	Verify(raw string) (int, error)
}

func Auth(tokens tokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		const prefix = "Bearer "
		header := c.GetHeader("Authorization")

		if len(header) < len(prefix) ||
			!strings.EqualFold(header[:len(prefix)], prefix) {
			unauthorized(c)
			return
		}

		raw := strings.TrimSpace(header[len(prefix):])
		userID, err := tokens.Verify(raw)
		if err != nil {
			unauthorized(c)
			return
		}

		c.Request.Header.Del("X-User-ID")
		c.Request.Header.Set("X-User-ID", strconv.Itoa(userID))

		c.Set("user_id", userID)
		c.Next()
	}
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"error": "unauthorized",
	})
}
