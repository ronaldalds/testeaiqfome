package schema

type LoginSchema struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RegisterSchema struct {
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required,min=3,max=50"`
	Active   bool   `json:"active" validate:"required"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}
