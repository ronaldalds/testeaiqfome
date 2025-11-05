package client

import (
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/ronaldalds/testeaiqfome/pkg/dto"
	"github.com/ronaldalds/testeaiqfome/pkg/middleware"
	"github.com/ronaldalds/testeaiqfome/pkg/schema"
	"github.com/ronaldalds/testeaiqfome/pkg/util"
)

type Controller struct {
	AppName    string
	AppVersion string
	Service    *Service
	Logger     *slog.Logger
}

// HealthHandler godoc
// @Summary Health
// @Description Health
// @Tags Health
// @Success 200 {object} string
// @Router / [get]
func (c *Controller) HealthHandler(ctx *fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON("OK")
}

// LoginHandler godoc
// @Summary Login
// @Description Login
// @Tags Auth
// @Accept json
// @Produce json
// @Param login body schema.LoginSchema true "Login"
// @Success 200 {object} dto.TokenDto
// @Failure 400 {object} dto.ResponseErrorDto
// @Router /auth/login [post]
func (c *Controller) LoginHandler(ctx *fiber.Ctx) error {
	var reqBody schema.LoginSchema
	if err := ctx.BodyParser(&reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid JSON body: %v", err))
	}
	if err := util.ValidateStruct(reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	user, err := c.Service.Login(reqBody)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	accessToken, err := c.Service.GenerateJwt(user)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return ctx.Status(fiber.StatusOK).JSON(dto.TokenDto{
		AccessToken: accessToken,
	})
}

// RegisterHandler godoc
// @Summary Register
// @Description Register
// @Tags Auth
// @Accept json
// @Produce json
// @Param register body schema.RegisterSchema true "Register"
// @Success 201 {object} dto.ClientDto
// @Failure 400 {object} dto.ResponseErrorDto
// @Router /auth/register [post]
func (c *Controller) RegisterHandler(ctx *fiber.Ctx) error {
	var reqBody schema.RegisterSchema
	if err := ctx.BodyParser(&reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid JSON body: %v", err))
	}
	if err := util.ValidateStruct(reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	client, err := c.Service.Register(reqBody)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	res, err := client.ToClientDto(nil)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

// GetClientsHandler godoc
// @Summary Get clients
// @Description Get clients
// @Security BearerAuth
// @Tags Clients
// @Produce json
// @Param page query int false "Page" default(1)
// @Param limit query int false "Limit" default(10)
// @Success 200 {array} dto.ListClientsDto
// @Failure 400 {object} dto.ResponseErrorDto
// @Failure 404 {object} dto.ResponseErrorDto
// @Router /clients [get]
func (c *Controller) GetClientsHandler(ctx *fiber.Ctx) error {
	var reqParam schema.PaginateSchema
	if err := ctx.QueryParser(&reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid query: %v", err))
	}
	if err := util.ValidateStruct(reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	clients, err := c.Service.GetClients()
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}

	countClients := uint(len(clients))

	if err := util.Pagination(reqParam.Page, reqParam.Limit, &clients); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	var clientsDto []dto.ClientDto
	for _, cl := range clients {
		var products []dto.ProductDto
		if len(cl.Favorites) > 0 {
			var ids []uint
			for _, favorite := range cl.Favorites {
				ids = append(ids, favorite.ProdutoID)
			}

			products, err = c.Service.GetFavorite(ids)
			if err != nil {
				return fiber.NewError(fiber.StatusBadRequest, err.Error())
			}
		}
		res, err := cl.ToClientDto(products)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		clientsDto = append(clientsDto, res)
	}

	res := &dto.ListClientsDto{
		Page:  reqParam.Page,
		Limit: reqParam.Limit,
		Total: countClients,
		Data:  clientsDto,
	}

	return ctx.Status(fiber.StatusOK).JSON(res)
}

// GetClientByIDHandler godoc
// @Summary Get client by id
// @Description Get client by id
// @Security BearerAuth
// @Tags Clients
// @Produce json
// @Param id path int true "ID"
// @Success 200 {object} dto.ClientDto
// @Failure 400 {object} dto.ResponseErrorDto
// @Failure 404 {object} dto.ResponseErrorDto
// @Router /clients/{id} [get]
func (c *Controller) GetClientByIDHandler(ctx *fiber.Ctx) error {
	var reqParam schema.ClientIDSchema
	if err := ctx.ParamsParser(&reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid param: %v", err))
	}
	if err := util.ValidateStruct(reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	client, err := c.Service.GetClientByID(reqParam.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}

	var products []dto.ProductDto
	if len(client.Favorites) > 0 {
		var ids []uint
		for _, favorite := range client.Favorites {
			ids = append(ids, favorite.ProdutoID)
		}

		products, err = c.Service.GetFavorite(ids)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
	}

	res, err := client.ToClientDto(products)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return ctx.Status(fiber.StatusOK).JSON(res)
}

// UpdateClientHandler godoc
// @Summary Update client
// @Description Update client
// @Security BearerAuth
// @Tags Clients
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param client body schema.UpdateClientSchema true "Client"
// @Success 200 {object} dto.ClientDto
// @Failure 400 {object} dto.ResponseErrorDto
// @Router /clients/{id} [put]
func (c *Controller) UpdateClientHandler(ctx *fiber.Ctx) error {
	var reqParam schema.ClientIDSchema
	if err := ctx.ParamsParser(&reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid param: %v", err))
	}
	if err := util.ValidateStruct(reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	claims := ctx.Locals("claimsData").(*middleware.JwtClaims)
	if claims.ID != reqParam.ID {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized, you can edit it yourself.")
	}

	var reqBody schema.UpdateClientSchema
	if err := ctx.BodyParser(&reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid JSON body: %v", err))
	}
	if err := util.ValidateStruct(reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	products, err := c.Service.GetFavorite(reqBody.Favorites)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	client, err := c.Service.UpdateClient(reqParam.ID, reqBody)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	res, err := client.ToClientDto(products)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return ctx.Status(fiber.StatusOK).JSON(res)
}

// DeleteClientHandler godoc
// @Summary Delete client
// @Description Delete client
// @Security BearerAuth
// @Tags Clients
// @Param id path int true "ID"
// @Success 204
// @Failure 400 {object} dto.ResponseErrorDto
// @Router /clients/{id} [delete]
func (c *Controller) DeleteClientHandler(ctx *fiber.Ctx) error {
	var reqParam schema.ClientIDSchema
	if err := ctx.ParamsParser(&reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("invalid param: %v", err))
	}
	if err := util.ValidateStruct(reqParam); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	claims := ctx.Locals("claimsData").(*middleware.JwtClaims)
	if claims.ID != reqParam.ID {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized, you can delete it yourself.")
	}

	if err := c.Service.DeleteClient(reqParam.ID); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}
