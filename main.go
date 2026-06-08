package main

import (
	"smartbyteAcademy/internal/config"
	"smartbyteAcademy/internal/database"

	"github.com/gofiber/fiber/v3"
)

func main() {
	conf := config.LoadEnv()
	app := fiber.New()

	_ = database.Connect(conf.Database)

	app.Listen(conf.Server.Host + ":" + conf.Server.Port)
}