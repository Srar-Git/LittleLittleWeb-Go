package middleware

import (
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

var secretKey = []byte("!@#$qwer")

func Authentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		//log.Println("c.Request.Method", c.Request.Method)
		//rsp := &base.ResponseData{
		//	ErrorCode:    "",
		//	ErrorMessage: "",
		//	Success:      true,
		//	Data:         nil,
		//}
		tokenString, err := c.Cookie("jwt_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "未登录"})
			c.Set("logged", false)
			c.Next()
			return
		}

		// 解析 JWT
		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
			return secretKey, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Token 无效"})
			c.Abort()
			return
		}
		// 将用户名存入上下文
		c.Set("username", claims["username"])
		c.Set("logged", true)
		c.Next()
	}
}

// 生成 JWT Token
func generateToken(username string) (string, error) {
	claims := jwt.MapClaims{
		"userName": username,
		"exp":      time.Now().Add(time.Minute * 2).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// Login 登录接口（设置 HttpOnly Cookie）
func Login(c *gin.Context) {
	username := c.Request.Header.Get("username")
	password := c.Request.Header.Get("password")

	fmt.Printf("username: %s, pwd: %s", username, password)
	// 假设用户名密码固定
	if username == "admin" && password == "123456" {
		token, _ := generateToken(username)

		// 设置 JWT 到 HttpOnly Cookie
		c.SetCookie("jwt_token", token, 7200, "/", "localhost", false, true) // HttpOnly
		c.JSON(http.StatusOK, gin.H{"message": "登录成功"})
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户名或密码错误"})
	}
}
