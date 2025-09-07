package ops

import (
	"LittleLittleWeb/pkg/database"
	"errors"
	"fmt"
)

func GetAllArticlesOrderByCreateTime() ([]database.Article, error) {
	var articles []database.Article
	res := database.QueryAll(&database.Article{}, &articles, "created_at DESC")
	if res.Error != nil {
		return nil, res.Error
	}
	return articles, nil
}

func GetUserArticlesByUserId(userID uint) ([]*database.Article, error) {
	var articles []*database.Article
	if err := database.GetDb().Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(articles).Error; err != nil {
		return articles, err
	} else {
		return articles, nil
	}
}

func GetUserArticleById(articleID uint) (*database.Article, error) {
	article := &database.Article{}
	condition := &database.Article{ID: articleID}
	res := database.QueryFind(condition, article)
	if res.RowsAffected == 0 {
		return nil, errors.New(fmt.Sprintf("article with id %d not exist", articleID))
	}
	if res.Error != nil {
		return nil, res.Error
	}
	return article, nil
}

func GetAndFillArticlesByCategory(category *database.Category) error {
	if err := database.GetDb().Preload("Articles").First(category, category.ID).Error; err != nil {
		return err
	}
	return nil
}
