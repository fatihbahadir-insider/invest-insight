package controller

import (
	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/pkg/response"
	"investinsight/backend/internal/service"
)

type AssetController struct {
	assetService service.AssetService
}

func NewAssetController(assetService service.AssetService) *AssetController {
	return &AssetController{assetService: assetService}
}

func (ctl *AssetController) List(c *fiber.Ctx) error {
	assets, err := ctl.assetService.List(c.Context(), c.Query("type"))
	if err != nil {
		return err
	}
	return response.Success(c, assets)
}
