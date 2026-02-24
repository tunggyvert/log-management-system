package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"log-backend/database"
	"log-backend/handlers"
	"log-backend/middleware"
	"log-backend/repository"
	"log-backend/services"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()
	defer database.CloseApp()

	// --- Dependency Injection ---
	userRepo := repository.NewUserRepo(database.DB)
	authService := services.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService)

	logRepo := repository.NewLogRepository(database.DB)
	logService := services.NewLogService(logRepo)
	logHandler := handlers.NewLogHandler(logService)

	retentionRepo := repository.NewRetentionRepository(database.DB)
	retentionService := services.NewRetentionService(retentionRepo)

	alertRepo := repository.NewAlertRepository(database.DB)
	alertRuleRepo := repository.NewAlertRuleRepository(database.DB)
	notifier := services.NewNotifier(alertRuleRepo)
	alertService := services.NewAlertService(alertRepo, notifier)
	alertHandler := handlers.NewAlertHandler(alertService)

	// --- Start Retention Worker (auto-delete logs older than 7 days) ---
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go retentionService.StartWorker(ctx, 7)

	// --- Start Alert Worker (scan every 30s for anomalies) ---
	alertTenants := []string{
		"11111111-1111-1111-1111-111111111111",
		"22222222-2222-2222-2222-222222222222",
	}
	go alertService.StartAlertWorker(ctx, alertTenants)

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Backend is running",
		})
	})

	api := app.Group("/api")

	// Public routes
	api.Post("/login", authHandler.Login)

	// Protected routes (require valid JWT)
	protected := api.Group("/", middleware.Protected())
	protected.Get("/dashboard", logHandler.GetDashboard)
	protected.Get("/logs/search", logHandler.SearchLogs)
	protected.Get("/alerts", alertHandler.GetAlerts)
	protected.Put("/alerts/:id/read", alertHandler.MarkAlertAsRead)
	protected.Get("/alerts/notifications", alertHandler.GetNotificationRules)
	protected.Post("/alerts/notifications", alertHandler.CreateNotificationRule)

	// Admin-only routes
	admin := protected.Group("/admin", middleware.RequireRole("admin"))
	_ = admin

	go func() {
		if err := app.Listen(":8080"); err != nil {
			log.Fatalf("Failed to start server: %v\n", err)
		}
	}()

	log.Println("Server started on :8080")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	app.Shutdown()
}
