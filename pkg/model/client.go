package model

import (
	"github.com/ronaldalds/testeaiqfome/pkg/dto"
	"gorm.io/gorm"
)

type ClientModel struct {
	gorm.Model
	Name      string          `gorm:"size:50;not null" validate:"required,min=3,max=50,regexp=^[a-zA-Z]+$"`
	Email     string          `gorm:"uniqueIndex;not null" validate:"required,email"`
	Password  string          `gorm:"not null" validate:"required" json:"-"`
	Favorites []FavoriteModel `gorm:"foreignKey:ClienteID"`
	Active    bool            `gorm:"default:true"`
}

func (c *ClientModel) ToClientDto(favorites []dto.ProductDto) (dto.ClientDto, error) {
	var client dto.ClientDto

	client.ID = c.ID
	client.Name = c.Name
	client.Email = c.Email
	client.Active = c.Active

	if favorites != nil {
		client.Favorites = favorites
	}
	return client, nil
}
