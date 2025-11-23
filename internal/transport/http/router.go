package http

import (
	"primetop_back/internal/app"
	"primetop_back/internal/transport/http/handlers"

	"github.com/gin-gonic/gin"
)

func MainRouter(r *gin.RouterGroup, a *app.App) {
	r.GET("/health", func(ctx *gin.Context) { handlers.Health(ctx, a) })
}

// func AdminRouter(r *gin.RouterGroup, a *app.App) {
// 	admin := r.Group("", middlewares.AdminOnly(a)
// 	admin.GET("/admin/users", func(ctx *gin.Context) { handlers.ListUsers(ctx, a) })
// 	admin.POST("/admin/users", func(ctx *gin.Context) { handlers.CreateUserWithRoles(ctx, a) })
// 	admin.PUT("/admin/users/:id", func(ctx *gin.Context) { handlers.UpdateUserAdmin(ctx, a) })
// }
