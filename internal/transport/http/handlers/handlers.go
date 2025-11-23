package handlers

import (
	"net/http"
	"primetop_back/internal/app"

	"github.com/gin-gonic/gin"
)

// Health
// @Summary Health
// @Description Health check
// @Tags Health
// @Success 200
// @Router /health [post]
func Health(ctx *gin.Context, a *app.App) {
	ctx.Status(http.StatusOK)
}
