package auth

import (
	"LittleLittleWeb/pkg/database"
	"LittleLittleWeb/pkg/database/ops"
	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
)

func VerifyToken(tokenString string) (bool, jwt.MapClaims) {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
		return Secret, nil
	})
	if err != nil || !token.Valid {
		return false, claims
	}
	return true, claims
}

func VerifyPassword(password, hashedPassword string) error {
	println("p: " + password)
	println("dp: " + hashedPassword)
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func LoginCheck(username, password string) (*database.User, string, error) {
	var err error
	u, err := ops.GetUserByName(username)
	if err != nil {
		return nil, "", err
	}
	err = VerifyPassword(password, u.Password)
	if err != nil {
		return nil, "", err
	}

	token, err := GenerateToken(u.ID)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}
