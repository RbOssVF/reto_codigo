package core

import (
	"api-go/src/routes"

	"github.com/gofiber/fiber/v2"
)

func NewApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "API Go funcionando"})
	})

	app.Mount("/api", routes.Routes(Cfg.NodeAPIURL))

	return app
}
