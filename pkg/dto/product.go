package dto

type ProductRating struct {
	Rate  float64 `json:"rate"`
	Count uint    `json:"count"`
}

type ProductDto struct {
	ProductID     uint           `json:"id"`
	ProductTitle  string         `json:"title"`
	ProductPrice  float64        `json:"price"`
	ProductImage  string         `json:"image"`
	ProductRating *ProductRating `json:"rating,omitempty"`
}
