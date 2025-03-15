package service

import (
	"LittleLittleWeb/api/base"
	"LittleLittleWeb/api/middleware"
	"LittleLittleWeb/api/openapi/arg"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

type AuthService struct {
}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) Login(c *gin.Context, loginInfo *arg.LoginRequest) (*arg.LoginResponse, error) {

	//data, err := json.Marshal(loginInfo)
	//if err != nil {
	//	log.Default().Fatal("Failed to marshal article data.", zap.Any("article", loginInfo))
	//	return nil, errors.New("article wrong")
	//}
	username := loginInfo.UserName
	password := loginInfo.Password

	//fmt.Printf("username: %s, pwd: %s", username, password)
	token := ""
	rsp := &arg.LoginResponse{
		ResponseData: base.ResponseData{
			ErrorCode:    "",
			ErrorMessage: "",
			Success:      true,
		},
		Token: token,
	}
	if username == "admin" && password == "123456" {
		token, _ = generateToken(username)
		//c.SetCookie("jwt_token", token, 7200, "/", "localhost", false, true) // HttpOnly
		rsp.ResponseData.ErrorCode = strconv.Itoa(http.StatusOK)
		rsp.Token = token
	} else {
		rsp.ResponseData.Success = false
		rsp.ResponseData.ErrorCode = strconv.Itoa(http.StatusUnauthorized)
		rsp.ResponseData.ErrorMessage = "Wrong password or username"
	}
	return rsp, nil
}

// 生成 JWT Token
func generateToken(username string) (string, error) {
	claims := jwt.MapClaims{
		"userName": username,
		"exp":      time.Now().Add(time.Minute * 2).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(middleware.SecretKey)
}
