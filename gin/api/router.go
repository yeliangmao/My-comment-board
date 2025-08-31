package api

import (
	"Gin/api/handler"
	"Gin/api/middleware"

	"github.com/gin-gonic/gin"
)

func Run(r *gin.Engine) {
	Origin := r.Group("", middleware.OriginMiddleware())
	Origin.GET("/ping", handler.Ping)
	Origin.POST("/login", handler.Login)
	Origin.POST("/enroll", handler.Enroll)
	OnLine := Origin.Group("/", middleware.VerifyMiddleware())
	OnLine.GET("/parse", handler.Parse)
	OnLine.POST("/comment/posts", handler.CommentPosts)
	OnLine.GET("/comment/get", handler.CommentGet)
	OnLine.POST("/comment/download", handler.CommentDownload)
}
