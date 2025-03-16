package middleware

import (
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

var SecretKey = []byte("!@#$qwer")

func Authentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		//log.Println("c.Request.Method", c.Request.Method)
		//rsp := &base.ResponseData{
		//	ErrorCode:    "",
		//	ErrorMessage: "",
		//	Success:      false,
		//	Data:         nil,
		//}

		tokenString := c.Request.Header.Get("token")
		if tokenString == "" {
			//c.JSON(http.StatusUnauthorized, gin.H{"message": "未登录"})
			c.Set("logged", false)
			c.Next()
			return
		}

		// 解析 JWT
		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
			return SecretKey, nil
		})
		if err != nil || !token.Valid {
			//c.JSON(http.StatusUnauthorized, gin.H{"message": "Token 无效"})
			//c.Abort()
			return
		}
		// 将用户名存入上下文
		c.Set("username", claims["username"])
		c.Set("logged", true)
		c.Set("token", tokenString)
		c.Next()
	}
}
