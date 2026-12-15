package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r gin.IRouter, h *TransactionHandler) {
	r.POST("/transactions", h.Create)
	r.GET("/transactions", h.ReadAll)
	r.PUT("/transactions/:id", h.Update)
	r.DELETE("/transactions/:id", h.Delete)
}

// SetupMCPRoute mounts the MCP handler. It answers unsupported methods itself.
func SetupMCPRoute(r gin.IRouter, h http.Handler) {
	r.Match([]string{http.MethodPost, http.MethodGet, http.MethodDelete}, "/mcp", gin.WrapH(h))
}
