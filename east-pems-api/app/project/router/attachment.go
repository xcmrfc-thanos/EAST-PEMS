package router

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth"
	"east-pems/app/project/apis"
	"east-pems/common/actions"
	"east-pems/common/middleware"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerAttachmentRouter)
}

func registerAttachmentRouter(v1 *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) {
	api := apis.Attachment{}
	r := v1.Group("/attachment").Use(authMiddleware.MiddlewareFunc()).Use(middleware.AuthCheckRole()).Use(actions.PermissionAction())
	{
		r.POST("/upload", api.Upload)
		r.POST("/upload-chunk/init", api.UploadChunkInit)
		r.POST("/upload-chunk", api.UploadChunk)
		r.POST("/upload-merge", api.UploadMerge)
		r.PUT("/bind", api.Bind)
		r.GET("/:id/preview", api.Preview)
		r.GET("/:id/download", api.Download)
		r.GET("", api.GetPage)
		r.GET("/:id", api.Get)
		r.POST("", api.Insert)
		r.PUT("", api.Update)
		r.DELETE("", api.Delete)
	}
}
