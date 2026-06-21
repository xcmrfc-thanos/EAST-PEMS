package router

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth"
	"east-pems/app/project/apis"
	"east-pems/common/actions"
	"east-pems/common/middleware"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerProgressRouter)
}

func registerProgressRouter(v1 *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) {
	api := apis.Progress{}
	r := v1.Group("/progress").Use(authMiddleware.MiddlewareFunc()).Use(middleware.AuthCheckRole()).Use(actions.PermissionAction())
	{
		r.GET("/project/:projectId", api.ByProject)
		r.GET("", api.GetPage)
		r.GET("/:id", api.Get)
		r.POST("", api.Insert)
		r.PUT("", api.Update)
		r.DELETE("", api.Delete)
	}
}
