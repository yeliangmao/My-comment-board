package logic

import (
	"comment/comment"
	"comment/internal/svc"
	"comment/model"
	"context"
	"encoding/json"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"go.uber.org/zap"
)

type CommentGetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCommentGetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommentGetLogic {
	return &CommentGetLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

type CommentAndUser struct {
	model.Comment
	UserName string
}

func (l *CommentGetLogic) CommentGet(in *comment.CommentGetRequest) (*comment.CommentGetResponse, error) {
	// todo: add your logic here and delete this line
	var Response []*comment.CommentData
	key := "comment"
	var comments []CommentAndUser
	JsonStr := l.svcCtx.RDB.Get(model.Ctx, key).Val()
	if JsonStr == "" {
		if err := l.svcCtx.DB.Model(&model.Comment{}).Joins("join users on comments.user_id = users.id").Select("comments.*,users.user_name as user_name").Find(&comments).Error; err != nil {
			model.Logger.Error("Comment Get Error", zap.Error(err))
			return nil, err
		}
		data, _ := json.Marshal(comments)
		l.svcCtx.RDB.Set(model.Ctx, key, string(data), 10*time.Minute)
	} else {
		json.Unmarshal([]byte(JsonStr), &comments)
	}
	commentMap := MkCommentMap(comments)
	Response = BuildTree(commentMap[0], commentMap, 0, in.Id)

	model.Logger.Info("Comment Get", zap.Any("status", "ok"))
	return &comment.CommentGetResponse{
		Comments: Response,
	}, nil
}

func BuildTree(comments []CommentAndUser, commentMap map[int64][]CommentAndUser, depth int, user_id int64) []*comment.CommentData {
	var Response []*comment.CommentData
	for _, m := range comments {
		var res = comment.CommentData{
			CreatedAt: m.CreatedAt.String(),
			UserName:  m.UserName,
			Data:      m.Data,
			Depth:     int64(depth),
			Id:        int64(m.ID),
			Comments:  BuildTree(commentMap[int64(m.ID)], commentMap, depth+1, user_id),
			IsDeleter: false,
		}
		if m.UserId == user_id {
			res.IsDeleter = true
		}
		Response = append(Response, &res)
	}
	return Response
}

func MkCommentMap(comments []CommentAndUser) map[int64][]CommentAndUser {
	var CommentMap = make(map[int64][]CommentAndUser)
	for _, comment := range comments {
		CommentMap[comment.Pid] = append(CommentMap[comment.Pid], comment)
	}
	return CommentMap
}
