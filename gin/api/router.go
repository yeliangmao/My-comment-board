package api

import (
	"Gin/api/handler"
	"Gin/api/middleware"

	"github.com/gin-gonic/gin"
)

func Run(r *gin.Engine) {
	Origin := r.Group("", middleware.OriginMiddleware())
	// 关键修复：通配符必须命名（如/*any），且必须有处理函数
	Origin.OPTIONS("/*any", func(c *gin.Context) {
		// 无需额外逻辑，OriginMiddleware会处理OPTIONS请求
		c.Next()
	})

	// 原有路由不变
	Origin.GET("/ping", handler.Ping)
	Origin.POST("/login", handler.Login)
	Origin.POST("/enroll", handler.Enroll)
	OnLine := Origin.Group("/", middleware.VerifyMiddleware())
	OnLine.GET("/parse", handler.Parse)
	OnLine.POST("/comment/posts", handler.CommentPosts)
	OnLine.GET("/comment/get", handler.CommentGet)
	OnLine.POST("/comment/download", handler.CommentDownload)
}
