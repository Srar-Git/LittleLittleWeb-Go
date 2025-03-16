package service

import (
	"LittleLittleWeb/api/base"
	"LittleLittleWeb/api/openapi/arg"
	"LittleLittleWeb/common/auth"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type AuthService struct {
}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Login(c *gin.Context, loginInfo *arg.LoginRequest) (*arg.LoginResponse, error) {
	token := ""
	rsp := &arg.LoginResponse{
		ResponseData: base.ResponseData{
			ErrorCode:    "",
			ErrorMessage: "",
			Success:      true,
		},
		Token: token,
	}
	println("c.GetBool(\"logged\"): " + strconv.FormatBool(c.GetBool("logged")))
	if c.GetBool("logged") {
		rsp.Token = c.GetString("token")
		rsp.ResponseData.ErrorCode = strconv.Itoa(http.StatusOK)
		return rsp, nil
	}
	username := loginInfo.UserName
	password := loginInfo.Password
	println("u: " + username)
	// 调用 LoginCheck 对用户名和密码进行验证
	token, err := auth.LoginCheck(username, password)
	if err != nil {
		rsp.ResponseData.Success = false
		rsp.ResponseData.ErrorCode = strconv.Itoa(http.StatusUnauthorized)
		rsp.ResponseData.ErrorMessage = "Wrong password or username: " + err.Error()
	}
	rsp.ResponseData.ErrorCode = strconv.Itoa(http.StatusOK)
	rsp.Token = token
	return rsp, nil
}

//func (s *AuthService) Register(c *gin.Context, regInfo *arg.RegisterRequest) (*arg.RegisterResponse, error) {
//
//}
