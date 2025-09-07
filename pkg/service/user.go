package service

import (
	"LittleLittleWeb/pkg/api/base"
	"LittleLittleWeb/pkg/api/openapi/arg"
	"LittleLittleWeb/pkg/database/ops"
	"context"
)

const USER_TEMPLATE = "user.html"

type UserService struct {
}

func NewUserService() *UserService {
	return &UserService{}
}

func (s *UserService) GetUserInfo(ctx context.Context, user *arg.UserRequest) (*base.ResponseHtmlData, error) {
	dbUser, err := ops.GetUserByName(user.Username)
	if err != nil {
		return nil, err
	}
	rsp := &base.ResponseHtmlData{
		Template: USER_TEMPLATE,
		Data: &arg.UserResponse{
			User: dbUser,
		},
	}
	return rsp, nil
}
