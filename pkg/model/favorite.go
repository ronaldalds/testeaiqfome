package model

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/imroc/req/v3"
	"github.com/ronaldalds/testeaiqfome/pkg/dto"
	"gorm.io/gorm"
)

type FavoriteModel struct {
	gorm.Model
	ClienteID uint `gorm:"uniqueIndex:idx_cliente_produto"`
	ProdutoID uint `gorm:"uniqueIndex:idx_cliente_produto"`
}

func ToFavoritesDto(id []uint) ([]dto.ProductDto, error) {
	var products []dto.ProductDto
	var errReq error
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10)
	client := req.C()
	for _, id := range id {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() {
				<-sem
				wg.Done()
			}()
			resp, err := client.R().
				Get(fmt.Sprintf("https://fakestoreapi.com/products/%d", id))
			if err != nil {
				errReq = fmt.Errorf("failed to get product: %v", id)
				return
			}

			var product dto.ProductDto
			if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
				resp.Body.Close()
				errReq = fmt.Errorf("failed to get product: %v", id)
				return
			}
			resp.Body.Close()

			products = append(products, product)
		}()
	}
	wg.Wait()
	return products, errReq
}
