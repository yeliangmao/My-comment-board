package logic

import (
	"comment/model"
	"context"

	"comment/comment"
	"comment/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"go.uber.org/zap"
)

type CommentDownloadLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCommentDownloadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommentDownloadLogic {
	return &CommentDownloadLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CommentDownloadLogic) CommentDownload(in *comment.CommentDownloadRequest) (*comment.CommentDownloadResponse, error) {
	// todo: add your logic here and delete this line
	var Comment []model.Comment
	if err := l.svcCtx.DB.Where("user_id = ?", in.Id).Find(&Comment).Error; err != nil {
		model.Logger.Error("Comment find error", zap.Any("err", err))
		return nil, err
	}
	var Response []*comment.CommentData
	for _, m := range Comment {
		var res = comment.CommentData{
			CreatedAt: m.CreatedAt.String(),
			Data:      m.Data,
			Depth:     m.Pid,
			Id:        int64(m.ID),
			Comments:  nil,
			IsDeleter: false,
		}
		Response = append(Response, &res)
	}
	return &comment.CommentDownloadResponse{
		Comments: Response,
	}, nil
}
