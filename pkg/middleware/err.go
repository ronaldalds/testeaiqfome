package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ronaldalds/testeaiqfome/pkg/dto"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}
	return c.Status(code).JSON(dto.ResponseErrorDto{Error: message})
}
