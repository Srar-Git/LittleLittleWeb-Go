package arg

import "LittleLittleWeb/pkg/database"

type LoginRequest struct {
	Token    string `schema:"token"`
	UserName string `schema:"username" binding:"required"`
	Password string `schema:"password"`
}
type RegisterRequest struct {
	UserName string `schema:"username" binding:"required"`
	Password string `schema:"password" binding:"required"`
}
type LoginResponse struct {
	Token    string         `schema:"token"`
	UserInfo *database.User `schema:"userInfo"`
}
type RegisterResponse struct {
	Token string `schema:"token"`
}
