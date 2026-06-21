package router

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth"
	"east-pems/app/project/apis"
	"east-pems/common/actions"
	"east-pems/common/middleware"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerContractRouter)
}

func registerContractRouter(v1 *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) {
	api := apis.Contract{}
	r := v1.Group("/contract").Use(authMiddleware.MiddlewareFunc()).Use(middleware.AuthCheckRole()).Use(actions.PermissionAction())
	{
		r.GET("/export", api.Export)
		r.GET("/project/:projectId", api.ByProject)
		r.GET("", api.GetPage)
		r.GET("/:id", api.Get)
		r.POST("", api.Insert)
		r.PUT("", api.Update)
		r.DELETE("", api.Delete)
	}
}
