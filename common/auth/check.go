package auth

import (
	"LittleLittleWeb/database"
	"errors"
	"golang.org/x/crypto/bcrypt"
)

func VerifyPassword(password, hashedPassword string) error {
	println("p: " + password)
	println("dp: " + hashedPassword)
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func LoginCheck(username, password string) (string, error) {
	var err error
	u := &database.User{}
	condition := &database.User{Username: username}
	res := database.QueryFind(condition, u)
	if res.RowsAffected == 0 {
		return "", errors.New("username not exist")
	}
	if res.Error != nil {
		return "", res.Error
	}

	err = VerifyPassword(password, u.Password)
	if err != nil {
		return "", err
	}

	token, err := GenerateToken(u.ID)
	if err != nil {
		return "", err
	}
	return token, nil
}
