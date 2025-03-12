package arg

type ArticleRequest struct {
	ID uint `schema:"id" binding:"required"`
}
