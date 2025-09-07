package handler

import (
	"LittleLittleWeb/pkg/api"
	"LittleLittleWeb/pkg/api/base"
	"LittleLittleWeb/pkg/api/openapi/arg"
	"LittleLittleWeb/pkg/service"
	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	base.BasicHandler
	service *service.ArticleService
}

func NewArticleHandler() *ArticleHandler {
	return &ArticleHandler{
		BasicHandler: base.BasicHandler{},
		service:      service.NewArticleService(),
	}
}
func (h *ArticleHandler) RegisterRoute(router *api.ApiRouter) {
	router.POST("/createArticle", h.CreateArticle)
	router.GET("/articles", h.GetAllArticles)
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
func (h *ArticleHandler) GetAllArticles(ctx *gin.Context) {
	res, err := h.service.GetAllArticles(ctx)
	h.Response(ctx, res, err)
}
