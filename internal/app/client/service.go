package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/imroc/req/v3"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/ronaldalds/testeaiqfome/pkg/dto"
	"github.com/ronaldalds/testeaiqfome/pkg/middleware"
	"github.com/ronaldalds/testeaiqfome/pkg/model"
	"github.com/ronaldalds/testeaiqfome/pkg/schema"
	"github.com/ronaldalds/testeaiqfome/pkg/util"
	"gorm.io/gorm"
)

type Service struct {
	Config Config
	Secret string
	Logger *slog.Logger
}

func (s *Service) GenerateJwt(cliente *model.ClientModel) (string, error) {
	expire := s.Config.JwtExpireAccess

	token, err := util.GenerateJwtWithSecret(middleware.JwtClaims{
		ID:   cliente.ID,
		Type: "access_token",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    fmt.Sprintf("%s@%s", s.Config.AppName, s.Config.AppVersion),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expire)),
		},
	}, s.Config.Secret)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Login(req schema.LoginSchema) (*model.ClientModel, error) {
	var user model.ClientModel
	result := s.Config.DB.
		Where("email = ?", req.Email).
		First(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to login: username or password is incorrect")
	}

	if !util.CheckPasswordHash(req.Password, user.Password) {
		return nil, fmt.Errorf("failed to login: username or password is incorrect")
	}

	if !user.Active {
		return nil, fmt.Errorf("failed to login: user is inactive")
	}

	return &user, nil
}

func (s *Service) Register(req schema.RegisterSchema) (*model.ClientModel, error) {
	if err := util.ValidatePassword(req.Password); err != nil {
		return nil, fmt.Errorf("failed to register: %s", err.Error())
	}
	hash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to register: %s", err.Error())
	}
	client := model.ClientModel{
		Name:     req.Name,
		Email:    req.Email,
		Password: hash,
		Active:   req.Active,
	}

	if err := s.Config.DB.Create(&client).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return nil, fmt.Errorf("failed to register: %s", pgErr.Detail)
		}
		return nil, fmt.Errorf("failed to register: %s", err.Error())
	}

	return &client, nil
}

func (s *Service) GetClients() ([]model.ClientModel, error) {
	var clients []model.ClientModel
	if err := s.Config.DB.
		Preload("Favorites").
		Find(&clients).Error; err != nil {
		return nil, err
	}
	return clients, nil
}

func (s *Service) GetClientByID(id uint) (*model.ClientModel, error) {
	var client model.ClientModel
	if err := s.Config.DB.
		Preload("Favorites").
		Where("id = ?", id).
		First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

func (s *Service) UpdateClient(clientID uint, req schema.UpdateClientSchema) (*model.ClientModel, error) {
	var client model.ClientModel
	if err := s.Config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Preload("Favorites").
			Where("id = ?", clientID).
			First(&client).Error; err != nil {
			return err
		}
		if req.Password != "" {
			if err := util.ValidatePassword(req.Password); err != nil {
				return fmt.Errorf("failed to validate password: %s", err.Error())
			}
			hash, err := util.HashPassword(req.Password)
			if err != nil {
				return fmt.Errorf("failed to hash password: %s", err.Error())
			}
			client.Password = hash
		}
		client.Name = req.Name
		client.Email = req.Email
		client.Active = req.Active

		if req.Favorites != nil {
			var favorites []model.FavoriteModel
			for _, produtoID := range req.Favorites {
				favorites = append(favorites, model.FavoriteModel{
					ClienteID: client.ID,
					ProdutoID: produtoID,
				})
			}

			if err := tx.Model(&client).Association("Favorites").Clear(); err != nil {
				return fmt.Errorf("failed to clear favorites: %w", err)
			}

			if err := tx.Model(&client).Association("Favorites").Append(favorites); err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) {
					return fmt.Errorf("failed to update: %s", pgErr.Detail)
				}
				return fmt.Errorf("failed to update: %s", err.Error())
			}
		} else {
			if err := tx.Model(&client).Association("Favorites").Clear(); err != nil {
				return fmt.Errorf("failed to clear favorites: %w", err)
			}
		}

		if err := tx.Model(&client).Select("*").Updates(client).Error; err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				return fmt.Errorf("failed to update: %s", pgErr.Detail)
			}
			return fmt.Errorf("failed to update: %s", err.Error())
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &client, nil
}

func (s *Service) DeleteClient(clientID uint) error {
	if err := s.Config.DB.
		Where("id = ?", clientID).
		Delete(&model.ClientModel{}).Error; err != nil {
		return err
	}
	return nil
}

func (s *Service) GetFavorite(id []uint) ([]dto.ProductDto, error) {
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
				Get(fmt.Sprintf("%s/%d", s.Config.ApiBaseUrl, id))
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
