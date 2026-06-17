package route

import (
	"smartbyteAcademy/internal/handler"

	"github.com/gofiber/fiber/v3"
)

func UserRoutes(router fiber.Router, handler *handler.UserHandler) {
	router.Post("/users", handler.Create)
	router.Get("/users", handler.GetAll)
	router.Get("/users/:id", handler.GetById)
	// delete dan update
	router.Put("/users", handler.Update)
	router.Delete("/users/:id", handler.Delete)
}
