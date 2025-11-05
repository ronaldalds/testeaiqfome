package client

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ronaldalds/testeaiqfome/pkg/middleware"
)

type Router struct {
	jwtSecret  string
	Controller *Controller
}

func (r *Router) RegisterBaseRouter(router fiber.Router) {
	r.Health(router.Group("/"))
	r.Login(router.Group("/auth"))
	r.RegisterClient(router.Group("/auth"))
	r.Client(router.Group("/clients"))
}

func (r *Router) Health(router fiber.Router) {
	router.Get("/", r.Controller.HealthHandler)
}

func (r *Router) RegisterClient(router fiber.Router) {
	router.Post("/register",
		r.Controller.RegisterHandler,
	)
}

func (r *Router) Login(router fiber.Router) {
	router.Post("/login", r.Controller.LoginHandler)
}

func (r *Router) Client(router fiber.Router) {
	router.Get("/",
		middleware.JWTProtected(r.jwtSecret),
		r.Controller.GetClientsHandler,
	)
	router.Get("/:id",
		middleware.JWTProtected(r.jwtSecret),
		r.Controller.GetClientByIDHandler,
	)
	router.Put("/:id",
		middleware.JWTProtected(r.jwtSecret),
		r.Controller.UpdateClientHandler,
	)
	router.Delete("/:id",
		middleware.JWTProtected(r.jwtSecret),
		r.Controller.DeleteClientHandler,
	)
}
