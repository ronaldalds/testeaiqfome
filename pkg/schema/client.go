package schema

type ClientIDSchema struct {
	ID uint `param:"id" validate:"required"`
}

type UpdateClientSchema struct {
	Email     string `json:"email" validate:"required,email"`
	Name      string `json:"name" validate:"required,min=3,max=50"`
	Favorites []uint `json:"favorites,omitempty"`
	Active    bool   `json:"active" validate:"required"`
	Password  string `json:"password" validate:"omitempty,min=8,max=72"`
}
