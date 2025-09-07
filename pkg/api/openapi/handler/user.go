package handler

import (
	"LittleLittleWeb/pkg/api"
	"LittleLittleWeb/pkg/api/base"
	"LittleLittleWeb/pkg/api/openapi/arg"
	"LittleLittleWeb/pkg/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	base.BasicHandler
	service *service.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		BasicHandler: base.BasicHandler{},
		service:      service.NewUserService(),
	}
}
func (h *UserHandler) RegisterRoute(router *api.ApiRouter) {
	router.GET("/user", h.GetUserInfo)
}
func (h *UserHandler) GetUserInfo(ctx *gin.Context) {
	req := &arg.UserRequest{}
	println("1")
	if ae := h.BindCustomURL(ctx, req); ae != nil {
		h.Response(ctx, nil, ae)
		return
	}
	res, _ := h.service.GetUserInfo(ctx, req)
	h.ResponseHtml(ctx, res)
}
