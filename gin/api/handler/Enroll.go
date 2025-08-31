package handler

import (
	"Gin/api/request"
	"Gin/global/model"
	"Gin/srv/verify"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Enroll(context *gin.Context) {
	var E request.Enroll
	if err := context.ShouldBind(&E); err != nil {
		model.Logger.Error("user enroll failed", zap.Error(err))
		context.JSON(http.StatusBadRequest, gin.H{
			"code":    http.StatusBadRequest,
			"message": err.Error(),
		})
		return
	}
	index := model.VerifyCount
	model.VerifyCount++
	enroll, err := model.VerifyConnMap[model.VerifyIndex[index%len(model.VerifyIndex)]].UserEnroll(model.Ctx, &verify.UserEnrollRequest{
		Password: E.Password,
		Account:  E.UserName,
	})
	if err != nil {
		model.Logger.Error("user enroll failed", zap.Error(err))
		context.JSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"message": err.Error(),
		})
		return
	}
	model.Logger.Info("user enroll", zap.String("IP", context.Request.Header.Get("X-Forwarded-For")))
	context.JSON(http.StatusOK, gin.H{"code": http.StatusOK, "data": enroll, "message": "ok"})
}
