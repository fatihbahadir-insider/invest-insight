package controller

import (
	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/pkg/response"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

func (h *HealthController) Health(c *fiber.Ctx) error {
	return response.Success(c, fiber.Map{"status": "ok"})
}
