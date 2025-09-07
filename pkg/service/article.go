package service

import (
	"LittleLittleWeb/pkg/api/openapi/arg"
	"LittleLittleWeb/pkg/database/ops"
	"context"
	"encoding/json"
	"errors"
	"go.uber.org/zap"
	"log"
)

type ArticleService struct {
}

func NewArticleService() *ArticleService {
	return &ArticleService{}
}

func (s *ArticleService) CreateArticle(ctx context.Context, article *arg.ArticleRequest) (interface{}, error) {

	data, err := json.Marshal(article)
	if err != nil {
		log.Default().Fatal("Failed to marshal article data.", zap.Any("article", article))
		return nil, errors.New("article wrong")
	}

	return data, nil
}
func (s *ArticleService) GetAllArticles(ctx context.Context) (interface{}, error) {
	articles, err := ops.GetAllArticlesOrderByCreateTime()
	if err != nil {
		return nil, errors.New("all articles get wrong")
	}
	return articles, nil
}
