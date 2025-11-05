package e2etests

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/ronaldalds/testeaiqfome/pkg/schema"
)

func TestRegisterHandler(t *testing.T) {
	t.Run("Register Client duplicate", func(t *testing.T) {
		body := schema.RegisterSchema{
			Email:    "ralds@ralds.com",
			Name:     "ralds",
			Active:   true,
			Password: "Senha@123",
		}
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("err on convert struct to json: %v", err)
		}
		req := httptest.NewRequest("POST", "/test/auth/register", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusBadRequest {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusBadRequest, resp.StatusCode)
		}
	})
}
