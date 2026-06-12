package main

import (
	"smartbyteAcademy/internal/config"
	"smartbyteAcademy/internal/database"
	"smartbyteAcademy/internal/handler"
	"smartbyteAcademy/internal/repository"
	"smartbyteAcademy/internal/route"
	"smartbyteAcademy/internal/service"

	"github.com/gofiber/fiber/v3"
)

func main() {
	conf := config.LoadEnv()
	app := fiber.New()

	con := database.Connect(conf.Database)

	// repository
	userRepo := repository.NewUserRepository(con)

	// service
	userService := service.NewUserService(userRepo)

	// handler
	userHandler := handler.NewUserHandler(userService)

	// routes
	route.UserRoutes(app, userHandler)

	app.Listen(conf.Server.Host + ":" + conf.Server.Port)
}
