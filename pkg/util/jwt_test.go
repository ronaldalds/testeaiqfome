package util_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ronaldalds/testeaiqfome/pkg/middleware"
	"github.com/ronaldalds/testeaiqfome/pkg/util"
)

func TestGenerateJwtWithSecret(t *testing.T) {
	secret := "test_secret_key"

	claims := middleware.JwtClaims{
		ID:   1,
		Type: "access_token",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "test_issuer",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 1)),
		},
	}

	tokenString, err := util.GenerateJwtWithSecret(claims, secret)
	if err != nil {
		t.Errorf("GenerateJwtWithSecret failed: %v", err)
	}
	if tokenString == "" {
		t.Errorf("GenerateJwtWithSecret returned empty token")
	}

	token, err := jwt.ParseWithClaims(tokenString, &middleware.JwtClaims{}, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})

	if err != nil || !token.Valid {
		t.Errorf("ParseWithClaims failed: %v", err)
	}
	parsedClaims, ok := token.Claims.(*middleware.JwtClaims)
	if !ok {
		t.Errorf("Claims are not of type JwtClaims")
	}
	if parsedClaims.ID != claims.ID {
		t.Errorf("Expected ID %d, got %d", claims.ID, parsedClaims.ID)
	}
	if parsedClaims.Type != claims.Type {
		t.Errorf("Expected Type %s, got %s", claims.Type, parsedClaims.Type)
	}
	if parsedClaims.Issuer != claims.Issuer {
		t.Errorf("Expected Issuer %s, got %s", claims.Issuer, parsedClaims.Issuer)
	}
	if parsedClaims.IssuedAt.Unix() != claims.IssuedAt.Unix() {
		t.Errorf("Expected IssuedAt %d, got %d", claims.IssuedAt.Unix(), parsedClaims.IssuedAt.Unix())
	}
	if parsedClaims.ExpiresAt.Unix() != claims.ExpiresAt.Unix() {
		t.Errorf("Expected ExpiresAt %d, got %d", claims.ExpiresAt.Unix(), parsedClaims.ExpiresAt.Unix())
	}
}
