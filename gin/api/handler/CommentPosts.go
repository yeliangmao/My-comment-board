package handler

import (
	"Gin/api/request"
	"Gin/global/model"
	"Gin/srv/comment"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CommentPosts(context *gin.Context) {
	var C request.CommentPosts
	if err := context.ShouldBind(&C); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		model.Logger.Error("CommentPosts ShouldBind Error", zap.Any("err", err), zap.String("user", C.Name))
		return
	}
	context.Request.ParseForm()
	if C.Name == "" {
		C.Name = context.Request.Form.Get("name")
	}
	if C.Id == 0 {
		C.Id, _ = strconv.Atoi(context.Request.Form.Get("id"))
	}
	index := model.CommentCount
	model.CommentCount++
	fmt.Println(context.ContentType())
	fmt.Println(C.Id)
	post, err := model.CommentConnMap[model.CommentIndex[index%len(model.CommentIndex)]].CommentClient.CommentPost(model.Ctx, &comment.CommentPostRequest{
		Id:       int64(C.Id),
		Data:     C.Data,
		ParentId: int64(C.Pid),
	})
	if err != nil {
		model.Logger.Error("CommentPosts Post Error", zap.Any("err", err), zap.Any("user", C.Name))
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	model.Logger.Info("CommentPosts Post", zap.Any("post", post), zap.Any("user", C.Name))
	context.JSON(http.StatusOK, gin.H{"data": post})
	return
}
