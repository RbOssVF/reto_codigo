package utils

import "github.com/gofiber/fiber/v2"

type ApiResponse struct{}

var Response = &ApiResponse{}

type ResponseBody struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Details interface{} `json:"details,omitempty"`
}

func (r *ApiResponse) Success(c *fiber.Ctx, opts ...ResponseOption) error {
	cfg := defaultOpts()
	for _, opt := range opts {
		opt(&cfg)
	}

	return c.Status(cfg.StatusCode).JSON(ResponseBody{
		Success: true,
		Message: cfg.Message,
		Data:    cfg.Data,
	})
}

func (r *ApiResponse) Error(c *fiber.Ctx, opts ...ResponseOption) error {
	cfg := defaultOpts()
	for _, opt := range opts {
		opt(&cfg)
	}

	body := ResponseBody{
		Success: false,
		Message: cfg.Message,
	}

	if cfg.Details != nil {
		body.Details = cfg.Details
	}

	return c.Status(cfg.StatusCode).JSON(body)
}

type responseConfig struct {
	Message    string
	Data       interface{}
	Details    interface{}
	StatusCode int
}

type ResponseOption func(*responseConfig)

func defaultOpts() responseConfig {
	return responseConfig{
		Message:    "Operación exitosa",
		StatusCode: 200,
	}
}

func WithMessage(msg string) ResponseOption {
	return func(c *responseConfig) {
		c.Message = msg
	}
}

func WithData(data interface{}) ResponseOption {
	return func(c *responseConfig) {
		c.Data = data
	}
}

func WithDetails(details interface{}) ResponseOption {
	return func(c *responseConfig) {
		c.Details = details
	}
}

func WithStatusCode(code int) ResponseOption {
	return func(c *responseConfig) {
		c.StatusCode = code
	}
}
