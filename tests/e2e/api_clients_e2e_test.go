package e2etests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/ronaldalds/testeaiqfome/pkg/dto"
	"github.com/ronaldalds/testeaiqfome/pkg/schema"
)

func TestClientHandler(t *testing.T) {
	var Token dto.TokenDto

	t.Run("login client", func(t *testing.T) {
		body := schema.LoginSchema{
			Email:    "ralds@ralds.com",
			Password: "Senha@123",
		}
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("err on convert struct to json: %v", err)
		}
		req := httptest.NewRequest("POST", "/test/auth/login", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusOK, resp.StatusCode)
		}
		if err := json.NewDecoder(resp.Body).Decode(&Token); err != nil {
			t.Fatalf("err on decode: %v", err.Error())
		}
	})

	t.Run("List clients", func(t *testing.T) {
		var page uint = 1
		var limit uint = 10

		req := httptest.NewRequest("GET", fmt.Sprintf("/test/clients?page=%d&limit=%d", page, limit), strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", Token.AccessToken)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusOK, resp.StatusCode)
		}
		var clients dto.ListClientsDto
		if err := json.NewDecoder(resp.Body).Decode(&clients); err != nil {
			t.Fatalf("err on decode: %v", err.Error())
		}
		if clients.Limit != limit {
			t.Errorf("expected limit %d, got %d", limit, clients.Limit)
		}
		if clients.Page != page {
			t.Errorf("expected page %d, got %d", limit, clients.Limit)
		}
	})

	t.Run("List clients no token", func(t *testing.T) {
		var page uint = 1
		var limit uint = 10

		req := httptest.NewRequest("GET", fmt.Sprintf("/test/clients?page=%d&limit=%d", page, limit), strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusUnauthorized, resp.StatusCode)
		}
	})

	t.Run("Get client by id", func(t *testing.T) {
		var id uint = 1

		req := httptest.NewRequest("GET", fmt.Sprintf("/test/clients/%d", id), strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", Token.AccessToken)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusOK, resp.StatusCode)
		}
		var client dto.ClientDto
		if err := json.NewDecoder(resp.Body).Decode(&client); err != nil {
			t.Fatalf("err on decode: %v", err.Error())
		}
	})

	t.Run("Get client by ID that does not exist", func(t *testing.T) {
		var id uint = 2

		req := httptest.NewRequest("GET", fmt.Sprintf("/test/clients/%d", id), strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", Token.AccessToken)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusOK, resp.StatusCode)
		}
		var client dto.ClientDto
		if err := json.NewDecoder(resp.Body).Decode(&client); err != nil {
			t.Fatalf("err on decode: %v", err.Error())
		}
	})

	t.Run("Get client by id no token", func(t *testing.T) {
		var id uint = 1

		req := httptest.NewRequest("GET", fmt.Sprintf("/test/clients/%d", id), strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusUnauthorized, resp.StatusCode)
		}
	})

	t.Run("Update client by id", func(t *testing.T) {
		var id uint = 1
		body := schema.UpdateClientSchema{
			Email:     "ralds@ralds.com",
			Name:      "ralds",
			Favorites: []uint{1, 2, 3},
			Active:    true,
			Password:  "Senha@#23",
		}
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("err on convert struct to json: %v", err)
		}

		req := httptest.NewRequest("PUT", fmt.Sprintf("/test/clients/%d", id), bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", Token.AccessToken)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusOK, resp.StatusCode)
		}
		var client dto.ClientDto
		if err := json.NewDecoder(resp.Body).Decode(&client); err != nil {
			t.Fatalf("err on decode: %v", err.Error())
		}
		if client.Email != body.Email {
			t.Errorf("expected email %s, got %s", body.Email, client.Email)
		}
		if client.Name != body.Name {
			t.Errorf("expected name %s, got %s", body.Name, client.Name)
		}
		if len(client.Favorites) != len(body.Favorites) {
			t.Errorf("expected favorites %d, got %d", len(body.Favorites), len(client.Favorites))
		}
	})

	t.Run("Update client by id no token", func(t *testing.T) {
		var id uint = 1
		body := schema.UpdateClientSchema{
			Email:     "ralds@ralds.com",
			Name:      "ralds",
			Favorites: []uint{1, 2, 3},
			Active:    true,
			Password:  "Senha@#23",
		}
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("err on convert struct to json: %v", err)
		}

		req := httptest.NewRequest("PUT", fmt.Sprintf("/test/clients/%d", id), bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusUnauthorized, resp.StatusCode)
		}
	})

	t.Run("customer login after editing", func(t *testing.T) {
		body := schema.LoginSchema{
			Email:    "ralds@ralds.com",
			Password: "Senha@#23",
		}
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("err on convert struct to json: %v", err)
		}
		req := httptest.NewRequest("POST", "/test/auth/login", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusOK, resp.StatusCode)
		}
		if err := json.NewDecoder(resp.Body).Decode(&Token); err != nil {
			t.Fatalf("err on decode: %v", err.Error())
		}
	})

	t.Run("Delete client by id", func(t *testing.T) {
		var id uint = 1

		req := httptest.NewRequest("DELETE", fmt.Sprintf("/test/clients/%d", id), strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", Token.AccessToken)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusNoContent {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusNoContent, resp.StatusCode)
		}

	})

	t.Run("Delete client by id no token", func(t *testing.T) {
		var id uint = 1

		req := httptest.NewRequest("DELETE", fmt.Sprintf("/test/clients/%d", id), strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("err on test: %v", err.Error())
		}
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Errorf("err on status: expected %d, got %d", fiber.StatusUnauthorized, resp.StatusCode)
		}
	})
}
