package dto

type ClientDto struct {
	ID        uint         `json:"id"`
	Name      string       `json:"name"`
	Email     string       `json:"email"`
	Favorites []ProductDto `json:"favorites,omitempty"`
	Active    bool         `json:"active"`
}

type ListClientsDto struct {
	Page  uint        `json:"page"`
	Limit uint        `json:"limit"`
	Total uint        `json:"total"`
	Data  []ClientDto `json:"data"`
}
