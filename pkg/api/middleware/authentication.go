package middleware

import (
	"LittleLittleWeb/pkg/common/auth"
	"github.com/gin-gonic/gin"
)

func Authentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.Request.Header.Get("token")
		if tokenString == "" {
			c.Set("logged", false)
			c.Next()
			return
		}

		tokenValid, claims := auth.VerifyToken(tokenString)
		if !tokenValid {
			c.Next()
			return
		}
		c.Set("username", claims["username"])
		c.Set("logged", true)
		c.Set("token", tokenString)
		c.Next()
	}
}
