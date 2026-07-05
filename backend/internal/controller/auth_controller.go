package controller

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/dto"
	"investinsight/backend/internal/middleware"
	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/pkg/jwt"
	"investinsight/backend/internal/pkg/response"
	"investinsight/backend/internal/pkg/validator"
	"investinsight/backend/internal/service"
)

const (
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/api/v1/auth"
)

type AuthController struct {
	authService  service.AuthService
	isProduction bool
}

func NewAuthController(authService service.AuthService, isProduction bool) *AuthController {
	return &AuthController{authService: authService, isProduction: isProduction}
}

func (ctl *AuthController) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.BadRequest("INVALID_BODY", "request body is invalid")
	}
	if err := validator.Struct(req); err != nil {
		return apperrors.BadRequest("VALIDATION_ERROR", err.Error())
	}

	result, err := ctl.authService.Register(c.Context(), req)
	if err != nil {
		return err
	}

	ctl.setRefreshCookie(c, result.RefreshToken)
	return response.SuccessStatus(c, fiber.StatusCreated, dto.AuthResponse{
		AccessToken: result.AccessToken,
		User:        result.User,
	})
}

func (ctl *AuthController) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.BadRequest("INVALID_BODY", "request body is invalid")
	}
	if err := validator.Struct(req); err != nil {
		return apperrors.BadRequest("VALIDATION_ERROR", err.Error())
	}

	result, err := ctl.authService.Login(c.Context(), req)
	if err != nil {
		return err
	}

	ctl.setRefreshCookie(c, result.RefreshToken)
	return response.Success(c, dto.AuthResponse{
		AccessToken: result.AccessToken,
		User:        result.User,
	})
}

func (ctl *AuthController) Refresh(c *fiber.Ctx) error {
	token := c.Cookies(refreshCookieName)
	if token == "" {
		return apperrors.Unauthorized("MISSING_REFRESH_TOKEN", "refresh token cookie is missing")
	}

	result, err := ctl.authService.Refresh(c.Context(), token)
	if err != nil {
		return err
	}

	ctl.setRefreshCookie(c, result.RefreshToken)
	return response.Success(c, dto.AuthResponse{
		AccessToken: result.AccessToken,
		User:        result.User,
	})
}

func (ctl *AuthController) Logout(c *fiber.Ctx) error {
	ctl.clearRefreshCookie(c)
	return response.Success(c, nil)
}

func (ctl *AuthController) Me(c *fiber.Ctx) error {
	userID, ok := middleware.UserID(c)
	if !ok {
		return apperrors.Unauthorized("UNAUTHORIZED", "missing authentication context")
	}

	user, err := ctl.authService.Me(c.Context(), userID)
	if err != nil {
		return err
	}
	return response.Success(c, user)
}

func (ctl *AuthController) setRefreshCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     refreshCookiePath,
		MaxAge:   int(jwt.RefreshTokenTTL.Seconds()),
		HTTPOnly: true,
		Secure:   ctl.isProduction,
		SameSite: "Lax",
	})
}

func (ctl *AuthController) clearRefreshCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		Expires:  time.Unix(0, 0),
		HTTPOnly: true,
		Secure:   ctl.isProduction,
		SameSite: "Lax",
	})
}
