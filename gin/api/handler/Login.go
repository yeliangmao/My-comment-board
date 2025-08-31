package handler

import (
	"Gin/api/request"
	"Gin/global/model"
	"Gin/global/pkg"
	"Gin/srv/verify"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Login(context *gin.Context) {
	var L request.Login
	if err := context.ShouldBind(&L); err != nil {
		model.Logger.Error("Parse Login error", zap.Error(err))
		context.JSON(401, gin.H{
			"code":  401,
			"error": err.Error(),
		})
		return
	}
	index := model.CommentCount
	model.CommentCount++
	login, err := model.VerifyConnMap[model.VerifyIndex[index%len(model.VerifyIndex)]].UserLogin(model.Ctx, &verify.UserLoginRequest{
		Password: L.Password,
		Account:  L.Account,
	})
	if err != nil {
		model.Logger.Error("Login Error", zap.Error(err), zap.Any("serve", model.VerifyIndex[index%len(model.VerifyIndex)]))
		return
	}

	token, err := pkg.BuildToken(login.Id, login.Name)
	if err != nil {
		model.Logger.Error("token build error", zap.Error(err))
		return
	}
	model.Logger.Info("user on ling", zap.String("IP", context.Request.Header.Get("X-Forwarded-For")))
	context.JSON(http.StatusOK, gin.H{"token": token})
}
