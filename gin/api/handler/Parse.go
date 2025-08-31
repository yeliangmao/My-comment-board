package handler

import (
	"Gin/api/request"
	"Gin/global/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Parse(context *gin.Context) {
	var P request.Parse
	if err := context.ShouldBind(&P); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err})
		model.Logger.Error("Parse error", zap.Any("err", err))
	}
	model.Logger.Info("user parse", zap.String("IP", context.Request.Header.Get("X-Forwarded-For")))
	context.JSON(http.StatusOK, gin.H{"data": P})
}
