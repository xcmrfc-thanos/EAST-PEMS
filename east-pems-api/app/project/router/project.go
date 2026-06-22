package router

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth"
	"east-pems/app/project/apis"
	"east-pems/common/actions"
	"east-pems/common/middleware"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerProjectRouter)
}

func registerProjectRouter(v1 *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) {
	api := apis.Project{}
	r := v1.Group("/project").Use(authMiddleware.MiddlewareFunc()).Use(middleware.AuthCheckRole()).Use(actions.PermissionAction())
	{
		r.GET("/export", api.Export)
		r.GET("/dashboard", api.Dashboard)
		r.GET("/org/search", api.SearchOrg)
		r.GET("/:id/summary", api.Summary)
		r.GET("", api.GetPage)
		r.GET("/:id", api.Get)
		r.POST("", api.Insert)
		r.PUT("", api.Update)
		r.DELETE("", api.Delete)
	}
}
