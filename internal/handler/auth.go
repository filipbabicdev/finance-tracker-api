package handler

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// BearerAuth rejects requests without "Authorization: Bearer <token>".
// Both sides are hashed so the constant-time comparison always runs on
// equal-length input and does not leak the token length.
func BearerAuth(token string) gin.HandlerFunc {
	want := sha256.Sum256([]byte(token))

	return func(c *gin.Context) {
		scheme, got, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		gotHash := sha256.Sum256([]byte(got))

		if !ok || token == "" || !strings.EqualFold(scheme, "Bearer") ||
			subtle.ConstantTimeCompare(gotHash[:], want[:]) != 1 {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		c.Next()
	}
}
