package middleware

import (
	"Gin/global/model"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func OriginMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 添加调试日志，确认中间件被执行
		model.Logger.Info("OriginMiddleware triggered",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("origin", c.Request.Header.Get("Origin")))

		// 允许的源（临时用*测试，生产环境需指定）
		c.Header("Access-Control-Allow-Origin", "*")
		// 允许的方法
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, PATCH, DELETE")
		// 允许的请求头（必须包含前端所有自定义头）
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, token, custom-header")
		// 允许前端读取的响应头
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		// 预检请求有效期（秒）
		c.Header("Access-Control-Max-Age", "86400")

		// 处理OPTIONS预检请求
		if c.Request.Method == "OPTIONS" {
			model.Logger.Info("Handling OPTIONS request", zap.String("path", c.Request.URL.Path))
			c.AbortWithStatus(204) // 标准的预检响应状态码
			return
		}

		c.Next()
	}
}
