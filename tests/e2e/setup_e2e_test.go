package e2etests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/ronaldalds/testeaiqfome/internal/app/client"
	"github.com/ronaldalds/testeaiqfome/pkg/middleware"
	"github.com/ronaldalds/testeaiqfome/pkg/model"
	"github.com/ronaldalds/testeaiqfome/pkg/schema"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var app *fiber.App

func TestMain(m *testing.M) {
	app_name := "test"
	app_version := "v0.1.0"
	jwt_secret := "test_secret_key"
	jwt_expire_access := time.Second * 3600
	api_base_url := "https://fakestoreapi.com/products"

	app = fiber.New(fiber.Config{
		AppName:      app_name,
		ServerHeader: app_name,
		ErrorHandler: middleware.ErrorHandler,
	})
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("err on open db: %v", err.Error())
	}

	if err := db.AutoMigrate(&model.ClientModel{}, &model.FavoriteModel{}); err != nil {
		log.Fatalf("err on migrate db prod: %v", err)
	}

	router, err := client.New(client.Config{
		DB:              db,
		AppName:         app_name,
		AppVersion:      app_version,
		Secret:          jwt_secret,
		JwtExpireAccess: jwt_expire_access,
		ApiBaseUrl:      api_base_url,
	})
	if err != nil {
		log.Fatalf("err on new api: %v", err.Error())
	}

	router.RegisterBaseRouter(app.Group("/test"))

	createTestClient()

	result := m.Run()

	log.Println("finishing up e2e tests...")

	os.Exit(result)
}

func createTestClient() {
	body := schema.RegisterSchema{
		Email:    "ralds@ralds.com",
		Name:     "ralds",
		Active:   true,
		Password: "Senha@123",
	}

	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/test/auth/register", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		panic(fmt.Sprintf("err registering test client: %v", err))
	}

	if resp.StatusCode != fiber.StatusCreated && resp.StatusCode != fiber.StatusBadRequest {
		panic(fmt.Sprintf("err on status: expected %d, got %d", fiber.StatusCreated, resp.StatusCode))
	}
}
