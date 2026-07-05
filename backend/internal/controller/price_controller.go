package controller

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/pkg/response"
	"investinsight/backend/internal/service"
)

type PriceController struct {
	priceService service.PriceService
}

func NewPriceController(priceService service.PriceService) *PriceController {
	return &PriceController{priceService: priceService}
}

func (ctl *PriceController) List(c *fiber.Ctx) error {
	raw := c.Query("symbols")
	if raw == "" {
		return apperrors.BadRequest("MISSING_SYMBOLS", "symbols query parameter is required")
	}

	parts := strings.Split(raw, ",")
	symbols := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			symbols = append(symbols, trimmed)
		}
	}

	prices, err := ctl.priceService.GetPrices(c.Context(), symbols)
	if err != nil {
		return err
	}
	return response.Success(c, prices)
}
