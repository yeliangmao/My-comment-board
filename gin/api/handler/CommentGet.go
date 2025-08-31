package handler

import (
	"Gin/api/request"
	"Gin/global/model"
	"Gin/srv/comment"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CommentGet(context *gin.Context) {
	var C request.CommentGet
	if err := context.ShouldBind(&C); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		model.Logger.Error("CommentGet ShouldBind", zap.Any("err", err), zap.String("user", C.Name))
		return
	}
	index := model.CommentCount
	model.CommentCount++
	get, err := model.CommentConnMap[model.CommentIndex[index%len(model.CommentIndex)]].CommentClient.CommentGet(model.Ctx, &comment.CommentGetRequest{
		Id: int64(C.Id),
	})
	if err != nil {
		model.Logger.Error("CommentGet", zap.Any("err", err), zap.String("user", C.Name))
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	model.Logger.Info("CommentGet", zap.Any("get", get), zap.String("user", C.Name))
	context.JSON(http.StatusOK, gin.H{"data": get})
	return
}
