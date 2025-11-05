package middleware

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type JwtClaims struct {
	ID   uint   `json:"id"`
	Type string `json:"type"`
	jwt.RegisteredClaims
}

func JWTProtected(jwtSecret string) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		tokenString := strings.TrimPrefix(ctx.Get("Authorization"), "Bearer ")
		if tokenString == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "authorization header is empty")
		}

		claims := &JwtClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(jwtSecret), nil
		})
		if err != nil || !token.Valid {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
		}

		ctx.Locals("claimsData", claims)
		return ctx.Next()
	}
}
