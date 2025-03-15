package arg

import "LittleLittleWeb/api/base"

type LoginRequest struct {
	Token    string `schema:"token" binding:"required"`
	UserName string `schema:"username" binding:"required"`
	Password string `schema:"password"`
}
type LoginResponse struct {
	base.ResponseData
	Token string `schema:"token"`
}
