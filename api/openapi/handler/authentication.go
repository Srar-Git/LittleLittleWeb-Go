package handler

import (
	"LittleLittleWeb/api"
	"LittleLittleWeb/api/base"
	"LittleLittleWeb/api/openapi/arg"
	"LittleLittleWeb/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	base.BasicHandler
	service *service.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		BasicHandler: base.BasicHandler{},
		service:      service.NewAuthService(),
	}
}
func (h *AuthHandler) RegisterRoute(router *api.ApiRouter) {
	router.POST("/login", h.Login)
}
func (h *AuthHandler) Login(ctx *gin.Context) {
	req := &arg.LoginRequest{}
	if ae := h.ParamBind(ctx, req); ae != nil {
		h.Response(ctx, nil, ae)
		return
	}
	res, err := h.service.Login(ctx, req)
	h.Response(ctx, res, err)
}

//func (h *AuthHandler) Register(ctx *gin.Context) {
//	req := &arg.RegisterRequest{}
//	if ae := h.ParamBind(ctx, req); ae != nil {
//		h.Response(ctx, nil, ae)
//		return
//	}
//	res, err := h.service.Register(ctx, req)
//	h.Response(ctx, res, err)
//}
