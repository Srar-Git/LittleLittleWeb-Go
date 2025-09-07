package service

import (
	"LittleLittleWeb/pkg/api/openapi/arg"
	"LittleLittleWeb/pkg/common/auth"
	"LittleLittleWeb/pkg/database/ops"
	"errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type AuthService struct {
}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) LoginByToken(c *gin.Context) (*arg.LoginResponse, error) {
	token := ""
	rsp := &arg.LoginResponse{
		Token: token,
	}
	if c.GetBool("logged") {
		rsp.Token = c.GetString("token")
		usr, err := ops.GetUserByName(c.GetString("username"))
		if err != nil {
			return rsp, err
		}
		rsp.UserInfo = usr
		return rsp, nil
	}
	return rsp, errors.New("Token invalid or expired!")
}
func (s *AuthService) Login(c *gin.Context, loginInfo *arg.LoginRequest) (*arg.LoginResponse, error) {
	token := ""
	rsp := &arg.LoginResponse{
		Token: token,
	}

	println("c.GetBool(\"logged\"): " + strconv.FormatBool(c.GetBool("logged")))
	if c.GetBool("logged") {
		rsp.Token = c.GetString("token")
		return rsp, nil
	}
	username := loginInfo.UserName
	password := loginInfo.Password
	println("u: " + username)
	// 调用 LoginCheck 对用户名和密码进行验证
	user, token, err := auth.LoginCheck(username, password)
	if err != nil {
		return nil, errors.New("Wrong password or username: " + err.Error())
	}
	rsp.Token = token
	user.Password = ""
	rsp.UserInfo = user
	return rsp, nil
}

//func (s *AuthService) Register(c *gin.Context, regInfo *arg.RegisterRequest) (*arg.RegisterResponse, error) {
//
//}
