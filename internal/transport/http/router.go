package http

import (
	"primetop_back/internal/app"
	_ "primetop_back/internal/transport/http/middlewares"

	"github.com/gin-gonic/gin"
)

func MainRouter(r *gin.RouterGroup, a *app.App) {
}
func AdminRouter(r *gin.RouterGroup, a *app.App) {
	// admin := r.Group("", middlewares.AdminOnly(a))
}
func OauthRouter(r *gin.RouterGroup, a *app.App) {
}
