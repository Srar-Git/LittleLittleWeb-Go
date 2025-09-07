package ops

import (
	"LittleLittleWeb/pkg/database"
	"errors"
)

func GetUserByName(username string) (*database.User, error) {
	u := &database.User{}
	condition := &database.User{Username: username}
	res := database.QueryFind(condition, u)
	if res.RowsAffected == 0 {
		return nil, errors.New("username not exist")
	}
	if res.Error != nil {
		return nil, res.Error
	}
	return u, nil
}

func GetUserById(userID uint) (*database.User, error) {
	u := &database.User{}
	condition := &database.User{ID: userID}
	res := database.QueryFind(condition, u)
	if res.RowsAffected == 0 {
		return nil, errors.New("username not exist")
	}
	if res.Error != nil {
		return nil, res.Error
	}
	return u, nil
}
