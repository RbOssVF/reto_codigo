package handlers

import (
	"api-go/src/common/utils"
	"api-go/src/schemas"
	"api-go/src/services"

	"github.com/gofiber/fiber/v2"
)

type QRFullResponse struct {
	Q     [][]float64           `json:"q"`
	R     [][]float64           `json:"r"`
	Stats *services.StatsResult `json:"stats"`
}

func QRHandler(nodeAPIURL string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req schemas.QRRequest

		if err := c.BodyParser(&req); err != nil {
			return utils.Response.Error(c,
				utils.WithMessage("JSON inválido"),
				utils.WithStatusCode(400),
			)
		}

		if err := req.Validate(); err != nil {
			return utils.Response.Error(c,
				utils.WithMessage(err.Error()),
				utils.WithStatusCode(400),
			)
		}

		qr, err := services.QRDecompose(req.Matriz)
		if err != nil {
			return utils.Response.Error(c,
				utils.WithMessage(err.Error()),
				utils.WithStatusCode(500),
			)
		}

		stats, err := services.FetchStats(nodeAPIURL, qr.Q, qr.R)
		if err != nil {
			return utils.Response.Error(c,
				utils.WithMessage(err.Error()),
				utils.WithStatusCode(502),
			)
		}

		return utils.Response.Success(c,
			utils.WithData(QRFullResponse{
				Q:     qr.Q,
				R:     qr.R,
				Stats: stats,
			}),
			utils.WithMessage("Proceso completado correctamente"),
		)
	}
}
