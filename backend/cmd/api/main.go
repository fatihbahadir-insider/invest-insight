package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"investinsight/backend/internal/aiprovider"
	"investinsight/backend/internal/config"
	"investinsight/backend/internal/controller"
	"investinsight/backend/internal/middleware"
	"investinsight/backend/internal/pkg/apperrors"
	"investinsight/backend/internal/priceprovider"
	"investinsight/backend/internal/repository"
	"investinsight/backend/internal/router"
	"investinsight/backend/internal/service"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := connectDB(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	assetRepo := repository.NewAssetRepository(db)
	insightRepo := repository.NewInsightRepository(db)
	holdingRepo := repository.NewHoldingRepository(db)
	priceHistoryRepo := repository.NewPriceHistoryRepository(db)

	authService := service.NewAuthService(userRepo, cfg.JWTAccessSecret, cfg.JWTRefreshSecret)
	assetService := service.NewAssetService(assetRepo)
	insightService := service.NewInsightService(insightRepo)
	priceService := service.NewPriceService(newPriceProvider(cfg))
	holdingService := service.NewHoldingService(holdingRepo, priceService)
	portfolioService := service.NewPortfolioService(holdingRepo, priceService)

	go service.NewPriceHistoryRecorder(assetRepo, priceHistoryRepo, priceService, cfg.PriceHistoryInterval).
		Start(context.Background())

	if cfg.InsightProvider == "ai" {
		generator := aiprovider.NewGeminiProvider(cfg.GeminiAPIKey, cfg.GeminiModel)
		go service.NewInsightRefresher(assetRepo, priceHistoryRepo, insightRepo, priceService, generator, cfg.InsightRefreshInterval).
			Start(context.Background())
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	middleware.Register(app)

	router.Register(app, &router.Controllers{
		Health:    controller.NewHealthController(),
		Auth:      controller.NewAuthController(authService, cfg.Env == "production"),
		Asset:     controller.NewAssetController(assetService),
		Insight:   controller.NewInsightController(insightService),
		Price:     controller.NewPriceController(priceService),
		Holding:   controller.NewHoldingController(holdingService),
		Portfolio: controller.NewPortfolioController(portfolioService),
	}, cfg.JWTAccessSecret)

	log.Fatal(app.Listen(fmt.Sprintf(":%s", cfg.Port)))
}

func newPriceProvider(cfg *config.Config) priceprovider.Provider {
	if cfg.PriceProvider == "live" {
		return priceprovider.NewLiveProvider()
	}
	return priceprovider.NewStaticProvider()
}

func connectDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func errorHandler(c *fiber.Ctx, err error) error {
	if appErr, ok := err.(*apperrors.AppError); ok {
		return c.Status(appErr.Status).JSON(fiber.Map{
			"success": false,
			"data":    nil,
			"error": fiber.Map{
				"code":    appErr.Code,
				"message": appErr.Message,
			},
		})
	}

	if fiberErr, ok := err.(*fiber.Error); ok {
		return c.Status(fiberErr.Code).JSON(fiber.Map{
			"success": false,
			"data":    nil,
			"error": fiber.Map{
				"code":    "HTTP_ERROR",
				"message": fiberErr.Message,
			},
		})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"success": false,
		"data":    nil,
		"error": fiber.Map{
			"code":    "INTERNAL_ERROR",
			"message": err.Error(),
		},
	})
}
