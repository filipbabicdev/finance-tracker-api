package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func authRouter(token string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", RootHandler(r, "test"))
	r.GET("/health", HealthHandler(&fakePinger{}))
	protected := r.Group("/", BearerAuth(token))
	protected.GET("/private", func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

func TestBearerAuth(t *testing.T) {
	tests := []struct {
		name   string
		token  string
		path   string
		header string
		want   int
	}{
		{"missing header", "secret", "/private", "", http.StatusUnauthorized},
		{"wrong token", "secret", "/private", "Bearer nope", http.StatusUnauthorized},
		{"wrong scheme", "secret", "/private", "Basic secret", http.StatusUnauthorized},
		{"token without scheme", "secret", "/private", "secret", http.StatusUnauthorized},
		{"empty configured token", "", "/private", "Bearer ", http.StatusUnauthorized},
		{"valid token", "secret", "/private", "Bearer secret", http.StatusOK},
		{"lowercase scheme", "secret", "/private", "bearer secret", http.StatusOK},
		{"root is public", "secret", "/", "", http.StatusOK},
		{"health is public", "secret", "/health", "", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			w := httptest.NewRecorder()
			authRouter(tt.token).ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Errorf("expected %d, got %d, body: %s", tt.want, w.Code, w.Body.String())
			}
		})
	}
}

func TestTransactionRoutesRequireToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetupRoutes(r.Group("/", BearerAuth("secret")), NewTransactionHandler(nil))

	for _, rt := range r.Routes() {
		req := httptest.NewRequest(rt.Method, rt.Path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: expected 401, got %d", rt.Method, rt.Path, w.Code)
		}
	}
}
