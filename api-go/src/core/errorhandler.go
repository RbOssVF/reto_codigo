package core

import (
	"api-go/src/common/utils"

	"github.com/gofiber/fiber/v2"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Error interno del servidor"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return utils.Response.Error(c,
		utils.WithMessage(message),
		utils.WithStatusCode(code),
	)
}
