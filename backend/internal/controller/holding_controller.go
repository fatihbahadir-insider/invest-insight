package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/middleware"
	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/pkg/response"
	"investinsight/backend/internal/pkg/validator"
	"investinsight/backend/internal/service"
)

type HoldingController struct {
	holdingService service.HoldingService
}

func NewHoldingController(holdingService service.HoldingService) *HoldingController {
	return &HoldingController{holdingService: holdingService}
}

func (ctl *HoldingController) List(c *fiber.Ctx) error {
	userID, ok := middleware.UserID(c)
	if !ok {
		return apperrors.Unauthorized("UNAUTHORIZED", "missing authentication context")
	}

	holdings, err := ctl.holdingService.List(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.Success(c, holdings)
}

func (ctl *HoldingController) Create(c *fiber.Ctx) error {
	userID, ok := middleware.UserID(c)
	if !ok {
		return apperrors.Unauthorized("UNAUTHORIZED", "missing authentication context")
	}

	var req dto.CreateHoldingRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.BadRequest("INVALID_BODY", "request body is invalid")
	}
	if err := validator.Struct(req); err != nil {
		return apperrors.BadRequest("VALIDATION_ERROR", err.Error())
	}

	holding, err := ctl.holdingService.Create(c.Context(), userID, req)
	if err != nil {
		return err
	}
	return response.SuccessStatus(c, fiber.StatusCreated, holding)
}

func (ctl *HoldingController) Get(c *fiber.Ctx) error {
	userID, ok := middleware.UserID(c)
	if !ok {
		return apperrors.Unauthorized("UNAUTHORIZED", "missing authentication context")
	}

	id, err := holdingIDParam(c)
	if err != nil {
		return err
	}

	holding, err := ctl.holdingService.Get(c.Context(), userID, id)
	if err != nil {
		return err
	}
	return response.Success(c, holding)
}

func (ctl *HoldingController) Update(c *fiber.Ctx) error {
	userID, ok := middleware.UserID(c)
	if !ok {
		return apperrors.Unauthorized("UNAUTHORIZED", "missing authentication context")
	}

	id, err := holdingIDParam(c)
	if err != nil {
		return err
	}

	var req dto.UpdateHoldingRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.BadRequest("INVALID_BODY", "request body is invalid")
	}
	if err := validator.Struct(req); err != nil {
		return apperrors.BadRequest("VALIDATION_ERROR", err.Error())
	}

	holding, err := ctl.holdingService.Update(c.Context(), userID, id, req)
	if err != nil {
		return err
	}
	return response.Success(c, holding)
}

func (ctl *HoldingController) Delete(c *fiber.Ctx) error {
	userID, ok := middleware.UserID(c)
	if !ok {
		return apperrors.Unauthorized("UNAUTHORIZED", "missing authentication context")
	}

	id, err := holdingIDParam(c)
	if err != nil {
		return err
	}

	if err := ctl.holdingService.Delete(c.Context(), userID, id); err != nil {
		return err
	}
	return response.Success(c, nil)
}

func holdingIDParam(c *fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return 0, apperrors.BadRequest("INVALID_ID", "holding id must be a positive integer")
	}
	return uint(id), nil
}
