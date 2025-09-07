package ops

import (
	"LittleLittleWeb/pkg/database"
)

func GetAndFillCategoriesByArticle(article *database.Article) error {
	if err := database.GetDb().Preload("Categories").First(article, article.ID).Error; err != nil {
		return err
	}
	return nil
}
