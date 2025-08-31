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

type UserLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserLoginLogic {
	return &UserLoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserLoginLogic) UserLogin(in *verify.UserLoginRequest) (*verify.UserLoginResponse, error) {
	// todo: add your logic here and delete this line
	var User model.User
	if err := l.svcCtx.DB.Where("user_name = ?", in.Account).Find(&User).Error; err != nil {
		model.Logger.Error("UserLogin Failed", zap.String("err", err.Error()))
		return nil, err
	}
	if User.ID == 0 {
		model.Logger.Error("User Unenroll")
		return nil, fmt.Errorf("User Unenroll")
	}
	if User.UserPassword != pkg.MD5(in.Password) {
		model.Logger.Error("User Password Isn't Match")
		return nil, fmt.Errorf("User Password Isn't Match")
	}
	model.Logger.Info("User Success", zap.String("status", "success"))
	return &verify.UserLoginResponse{
		Name: User.UserName,
		Id:   int64(User.ID),
	}, nil
}
