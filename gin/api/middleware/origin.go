package middleware

import "github.com/gin-gonic/gin"

func OriginMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 允许所有来源（生产环境建议指定具体域名）
		c.Header("Access-Control-Allow-Origin", "*")
		// 允许的请求方法
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, PATCH, DELETE")
		// 允许的请求头，必须包含token
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, token")
		// 允许前端读取的响应头
		c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin")
		// 预检请求的有效期（秒）
		c.Header("Access-Control-Max-Age", "86400")

		// 处理OPTIONS请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}

		c.Next()
	}
}
