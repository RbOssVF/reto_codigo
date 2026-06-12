package routes

import (
	"api-go/src/handlers"

	"github.com/gofiber/fiber/v2"
)

func Routes(nodeAPIURL string) *fiber.App {
	app := fiber.New()

	app.Post("/qr", handlers.QRHandler(nodeAPIURL))

	return app
}
