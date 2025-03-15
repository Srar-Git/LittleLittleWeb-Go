package arg

type LoginRequest struct {
	Token    uint   `schema:"token" binding:"required"`
	UserName string `schema:"username" binding:"required"`
	Password string `schema:"password"`
}
