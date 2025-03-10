package arg

import (
	"LittleLittleWeb/api/base"
)

type ArticleRequest struct {
	base.Request
	ID uint `schema:"id" binding:"required"`
}
