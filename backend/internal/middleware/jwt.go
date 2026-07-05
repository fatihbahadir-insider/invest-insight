package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/pkg/jwt"
)

const userIDLocalsKey = "userID"

func JWTAuth(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return apperrors.Unauthorized("UNAUTHORIZED", "missing or invalid authorization header")
		}

		claims, err := jwt.Parse(strings.TrimPrefix(header, "Bearer "), secret)
		if err != nil {
			return apperrors.Unauthorized("UNAUTHORIZED", "invalid or expired access token")
		}

		c.Locals(userIDLocalsKey, claims.UserID)
		return c.Next()
	}
}

func UserID(c *fiber.Ctx) (uint, bool) {
	id, ok := c.Locals(userIDLocalsKey).(uint)
	return id, ok
}
