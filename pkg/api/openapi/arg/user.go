package arg

import "LittleLittleWeb/pkg/database"

type UserRequest struct {
	Username string `schema:"username" binding:"required"`
	Token    string `schema:"token"`
}

type UserResponse struct {
	User *database.User
}
