package arg

import "LittleLittleWeb/api/base"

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
	base.ResponseData
	Token string `schema:"token"`
}
type RegisterResponse struct {
	base.ResponseData
	Token string `schema:"token"`
}
