package controller

import (
	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/middleware"
	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/pkg/response"
	"investinsight/backend/internal/service"
)

type PortfolioController struct {
	portfolioService service.PortfolioService
}

func NewPortfolioController(portfolioService service.PortfolioService) *PortfolioController {
	return &PortfolioController{portfolioService: portfolioService}
}

func (ctl *PortfolioController) Summary(c *fiber.Ctx) error {
	userID, ok := middleware.UserID(c)
	if !ok {
		return apperrors.Unauthorized("UNAUTHORIZED", "missing authentication context")
	}

	summary, err := ctl.portfolioService.Summary(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.Success(c, summary)
}
