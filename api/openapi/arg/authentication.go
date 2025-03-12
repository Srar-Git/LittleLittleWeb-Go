package arg

type LoginRequest struct {
	Token uint `schema:"token" binding:"required"`
}
