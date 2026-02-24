package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"

	"ingests/handler"
	"ingests/models"
	"ingests/workers"
)

func main() {
	log.Println("Starting Ingest Service...")

	//Initialize Database Connection (Targeting Postgres DB in Docker compose)
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://admin:admin123@localhost:5432/logdb?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()

	// Configure DB connection pool for High Performance
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("DB Ping failed: %v", err)
	}
	log.Println("Connected to PostgreSQL successfully.")

	// Initialize Central Event Channel (Buffer: 10,000 requests)
	eventChan := make(chan models.IngestEvent, 10000)

	// Initialize Worker Pool (10 Workers, Batch=100 or 2s)
	workerPool := workers.NewWorkerPool(db, eventChan, 10, 100, 2*time.Second)

	// Context for Graceful Shutdown
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	// Start Workers
	workerPool.Start(ctx, &wg)

	app := fiber.New(fiber.Config{
		BodyLimit:    1 * 1024 * 1024,
		ServerHeader: "Ingest HTTP",
	})

	httpHandler := handler.NewHTTPHandler(eventChan)
	httpHandler.SetupRoutes(app)

	// Start HTTP Server
	go func() {
		log.Println("Starting HTTP API Ingest on port 8081...")
		if err := app.Listen(":8081"); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Initialize Syslog UDP Handler
	// Assuming default Tenant for syslog test is 'tenant-1' from init.sql (replace with real UUID as needed)
	syslogDefaultTenant := os.Getenv("SYSLOG_DEFAULT_TENANT")
	if syslogDefaultTenant == "" {
		syslogDefaultTenant = "00000000-0000-0000-0000-000000000000" // Fallback placeholder
	}

	syslogHandler := handler.NewSyslogHandler(5140, syslogDefaultTenant, eventChan)
	if err := syslogHandler.Start(); err != nil {
		log.Fatalf("Failed to start Syslog handler: %v", err)
	}

	//Graceful Shutdown Implementation
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Wait for terminate signal
	<-quit
	log.Println("Received termination signal. Shutting down gracefully...")

	//Stop receiving new HTTP requests
	_ = app.Shutdown()
	log.Println("HTTP server stopped.")

	//don't have a clean shutdown hook for UDP in simple SyslogHandler,
	// but shutting down the app will cascade.

	//Signal workers to flush
	cancel()
	close(eventChan)

	//Wait for all workers to finish their batch inserts
	log.Println("Waiting for workers to finish processing queues...")
	wg.Wait()
	log.Println("All workers finished. Ingest Service exiting safely.")
}
