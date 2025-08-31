package middleware

import (
	"Gin/global/model"
	"Gin/global/pkg"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func VerifyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Request.Header.Get("token")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "You are not logged in yet",
			})
			model.Logger.Info("user not logged", zap.String("form", c.Request.Header.Values("X-Forwarded-For")[0]))
			return
		}
		parseToken, err := pkg.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": err.Error(),
			})
			model.Logger.Info("user's token parse failed", zap.String("form", c.Request.Header.Values("X-Forwarded-For")[0]), zap.String("error", err.Error()))
			return
		}
		name := parseToken["user"].(string)
		id := parseToken["id"].(float64)
		err = c.Request.ParseForm()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": err.Error(),
			})
			model.Logger.Info("user's form parse failed", zap.String("form", c.Request.Header.Values("X-Forwarded-For")[0]), zap.String("error", err.Error()))
			return
		}
		c.Request.Form.Set("name", name)
		c.Request.Form.Set("id", fmt.Sprintf("%.0f", id))
		fmt.Println(c.Request.Form.Get("id"))
		model.Logger.Info("user's token parsed", zap.String("form", c.Request.Header.Get("X-Forwarded-For")))
		c.Next()
	}
}
