package logic

import (
	"context"
	"fmt"
	"verify/model"
	"verify/pkg"

	"verify/internal/svc"
	"verify/verify"

	"github.com/zeromicro/go-zero/core/logx"
	"go.uber.org/zap"
)

type UserEnrollLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserEnrollLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserEnrollLogic {
	return &UserEnrollLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserEnrollLogic) UserEnroll(in *verify.UserEnrollRequest) (*verify.UserEnrollResponse, error) {
	// todo: add your logic here and delete this line
	var User model.User
	if err := l.svcCtx.DB.Where("user_name = ?", in.Account).Find(&User).Error; err != nil {
		model.Logger.Error("UserEnroll Failed", zap.String("err", err.Error()))
		return nil, err
	}
	if User.ID != 0 {
		model.Logger.Error("UserEnroll Failed", zap.String("err", "user already enrolled"))
		return nil, fmt.Errorf("user already enrolled")
	}
	User = model.User{
		UserName:     in.Account,
		UserPassword: pkg.MD5(in.Password),
	}
	if err := l.svcCtx.DB.Create(&User).Error; err != nil {
		model.Logger.Error("UserEnroll Failed", zap.String("err", err.Error()))
		return nil, err
	}
	model.Logger.Info("UserEnroll Success", zap.String("err", "success"))
	return &verify.UserEnrollResponse{}, nil
}
