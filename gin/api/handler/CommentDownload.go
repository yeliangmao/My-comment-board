package handler

import (
	"Gin/api/request"
	"Gin/global/model"
	"Gin/global/pkg"
	"Gin/srv/comment"
	"bytes"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CommentDownload(context *gin.Context) {
	var C request.CommentDownload
	if err := context.ShouldBind(&C); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		model.Logger.Error("CommentDownload ShouldBind", zap.Any("err", err), zap.String("user", C.Name))
		return // 添加 return，避免继续执行
	}
	index := model.CommentCount
	model.CommentCount++
	get, err := model.CommentConnMap[model.CommentIndex[index%len(model.CommentIndex)]].CommentClient.CommentDownload(model.Ctx, &comment.CommentDownloadRequest{
		Id: int64(C.Id),
	})
	if err != nil {
		model.Logger.Error("CommentDownload", zap.Any("err", err), zap.String("user", C.Name))
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var buffer bytes.Buffer
	err = pkg.ExportToXLSX(get.Comments, &buffer)
	if err != nil {
		model.Logger.Error("CommentDownload", zap.Any("err", err), zap.String("user", C.Name))
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 设置响应头
	context.Writer.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	context.Writer.Header().Set("Content-Disposition", "attachment; filename=\"comments.xlsx\"")
	context.Writer.Header().Set("Content-Length", fmt.Sprint(buffer.Len())) // 这里设置正确的长度

	// 将缓冲区中的文件流写入HTTP响应体
	http.ServeContent(context.Writer, context.Request, "comments.xlsx", time.Now(), bytes.NewReader(buffer.Bytes()))

}
