package logic

import (
	"comment/model"
	"context"
	"fmt"

	"comment/comment"
	"comment/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"go.uber.org/zap"
)

type CommentPostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCommentPostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommentPostLogic {
	return &CommentPostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CommentPostLogic) CommentPost(in *comment.CommentPostRequest) (*comment.CommentPostResponse, error) {
	// todo: add your logic here and delete this line
	var Comment = model.Comment{
		Data:   in.Data,
		Pid:    in.ParentId,
		UserId: in.Id,
	}
	if err := l.svcCtx.DB.Create(&Comment).Error; err != nil {
		model.Logger.Error("Comment Create error", zap.String("err", err.Error()), zap.String("user", fmt.Sprintf("%d", in.Id)))
		return nil, err
	}
	l.svcCtx.RDB.Del(model.Ctx, "comment")
	model.Logger.Info("Comment Success", zap.String("user", fmt.Sprintf("%d", in.Id)))
	return &comment.CommentPostResponse{}, nil
}
