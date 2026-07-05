package router

import (
	"github.com/gofiber/fiber/v2"

	"investinsight/backend/internal/controller"
	"investinsight/backend/internal/middleware"
)

type Controllers struct {
	Health    *controller.HealthController
	Auth      *controller.AuthController
	Asset     *controller.AssetController
	Insight   *controller.InsightController
	Price     *controller.PriceController
	Holding   *controller.HoldingController
	Portfolio *controller.PortfolioController
}

func Register(app *fiber.App, c *Controllers, accessSecret string) {
	v1 := app.Group("/api/v1")

	v1.Get("/health", c.Health.Health)

	auth := v1.Group("/auth")
	auth.Post("/register", c.Auth.Register)
	auth.Post("/login", c.Auth.Login)
	auth.Post("/refresh", c.Auth.Refresh)
	auth.Post("/logout", c.Auth.Logout)
	auth.Get("/me", middleware.JWTAuth(accessSecret), c.Auth.Me)

	protected := v1.Group("", middleware.JWTAuth(accessSecret))
	protected.Get("/assets", c.Asset.List)
	protected.Get("/insights", c.Insight.List)
	protected.Get("/prices", c.Price.List)

	protected.Get("/holdings", c.Holding.List)
	protected.Post("/holdings", c.Holding.Create)
	protected.Get("/holdings/:id", c.Holding.Get)
	protected.Put("/holdings/:id", c.Holding.Update)
	protected.Delete("/holdings/:id", c.Holding.Delete)

	protected.Get("/portfolio/summary", c.Portfolio.Summary)
}
