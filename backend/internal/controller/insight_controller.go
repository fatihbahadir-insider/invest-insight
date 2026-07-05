package controller

import (
	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/pkg/response"
	"investinsight/backend/internal/service"
)

type InsightController struct {
	insightService service.InsightService
}

func NewInsightController(insightService service.InsightService) *InsightController {
	return &InsightController{insightService: insightService}
}

func (ctl *InsightController) List(c *fiber.Ctx) error {
	insights, err := ctl.insightService.List(c.Context(), c.Query("type"))
	if err != nil {
		return err
	}
	return response.Success(c, insights)
}
