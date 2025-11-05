package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/swagger"
	"github.com/ronaldalds/testeaiqfome/internal/app/client"
	"github.com/ronaldalds/testeaiqfome/internal/env"
	"github.com/ronaldalds/testeaiqfome/pkg/database"
	"github.com/ronaldalds/testeaiqfome/pkg/middleware"
	"github.com/ronaldalds/testeaiqfome/pkg/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	_ "github.com/ronaldalds/testeaiqfome/docs"
)

func gracefulShutdown(ctx context.Context, app *fiber.App) {
	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v", err)
	}

	log.Println("Server exiting")
}

// @title           API TesteAiqfome
// @version         v0.1.0
// @description     API de Favoritos de Clientes
// @termsOfService  http://swagger.io/terms/
// @BasePath  /api/v1
//
//	@securityDefinitions.apikey  BearerAuth
//	@in              header
//	@name            Authorization
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app := fiber.New(fiber.Config{
		AppName:      env.AppName,
		ServerHeader: env.AppName,
		ErrorHandler: middleware.ErrorHandler,
		BodyLimit:    10 * 1024 * 1024,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Accept,Authorization,Content-Type",
		AllowCredentials: false,
		MaxAge:           300,
	}))

	app.Use(helmet.New(helmet.Config{
		XSSProtection: "1; mode=block",
	}))

	app.Get("/swagger/*", swagger.HandlerDefault)

	if err := Config(ctx, app); err != nil {
		log.Fatal(err.Error())
	}

	go func() {
		err := app.Listen(fmt.Sprintf(":%d", env.AppPort))
		if err != nil {
			panic(fmt.Sprintf("http server error: %s", err))
		}
	}()

	go gracefulShutdown(ctx, app)

	<-ctx.Done()
	log.Println("Graceful shutdown complete.")
}

func Config(ctx context.Context, app *fiber.App) error {
	sqlPsql, err := database.NewGorm(postgres.Open(env.DB.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("err on open db prod: %v", err)
	}

	if err := sqlPsql.AutoMigrate(&model.ClientModel{}, &model.FavoriteModel{}); err != nil {
		return fmt.Errorf("err on migrate db prod: %v", err)
	}

	api, err := client.New(client.Config{
		DB:              sqlPsql,
		AppName:         env.AppName,
		AppVersion:      env.AppVersion,
		Secret:          env.Secret,
		JwtExpireAccess: env.JwtExpireAccess,
		ApiBaseUrl:      env.ApiBaseUrl,
	})
	if err != nil {
		return fmt.Errorf("err on new api: %v", err)
	}

	api.RegisterBaseRouter(app.Group("/api/v1"))

	return nil
}
