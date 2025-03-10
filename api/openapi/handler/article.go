package handler

import (
	"LittleLittleWeb/api/base"
	"LittleLittleWeb/api/openapi/arg"
	"LittleLittleWeb/service"
	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	base.BasicHandler
	service *service.ArticleService
}

func (h *ArticleHandler) HTTPRegister(rg *gin.RouterGroup) {
	h.service = service.NewArticleService()
	rg.POST("/article", h.CreateArticle)

}
func (h *ArticleHandler) CreateArticle(ctx *gin.Context) {
	req := &arg.ArticleRequest{}
	if ae := h.ParamBind(ctx, req); ae != nil {
		h.Response(ctx, nil, ae)
		return
	}
	res, err := h.service.CreateArticle(ctx, req)
	h.Response(ctx, res, err)
}
