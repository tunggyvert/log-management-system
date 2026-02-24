package handler

import (
	"bufio"
	"log"

	"ingests/models"

	"github.com/gofiber/fiber/v2"
)

type HTTPHandler struct {
	eventChan chan<- models.IngestEvent
}

// NewHTTPHandler injects the worker channel
func NewHTTPHandler(eventChan chan<- models.IngestEvent) *HTTPHandler {
	return &HTTPHandler{
		eventChan: eventChan,
	}
}

// SetupRoutes registers the HTTP webhook endpoint
func (h *HTTPHandler) SetupRoutes(app *fiber.App) {
	// Route สำหรับรับ JSON ธรรมดา
	app.Post("/api/ingest", h.HandleIngest)
	// Route สำหรับรับ File Upload (File Batch)
	app.Post("/api/ingest/file", h.HandleFileBatch)
}

func (h *HTTPHandler) HandleIngest(c *fiber.Ctx) error {
	// Security 1: Authentication / Tenant Isolation
	tenantID := c.Get("X-Tenant-ID")
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Missing X-Tenant-ID header",
		})
	}

	// Identification
	source := c.Get("X-Log-Source")
	if source == "" {
		source = "http_api"
	}

	//Copy body so Fiber can recycle its internal request structures
	bodyBytes := c.Body()
	if len(bodyBytes) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Empty payload",
		})
	}

	payloadCopy := make([]byte, len(bodyBytes))
	copy(payloadCopy, bodyBytes)

	select {
	case h.eventChan <- models.IngestEvent{
		TenantID: tenantID,
		Source:   source,
		Payload:  payloadCopy,
	}:
		// HTTP 202 Accepted (Fastest response, Queued in background)
		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
			"status": "queued",
		})
	default:
		// Queue is completely full (Backpressure handling)
		log.Printf("[HTTP Handler] WARN: Ingest queue is FULL, dropping log for tenant %s", tenantID)
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "Server is too busy, queue full",
		})
	}
}

// HandleFileBatch รองรับการอัปโหลดไฟล์ log (.log, .csv, jsonlines)
func (h *HTTPHandler) HandleFileBatch(c *fiber.Ctx) error {
	tenantID := c.Get("X-Tenant-ID")
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Missing X-Tenant-ID header",
		})
	}

	source := c.Get("X-Log-Source")
	if source == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing X-Log-Source header (e.g., windows, syslog, aws_cloudtrail)",
		})
	}

	file, err := c.FormFile("log_file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing 'log_file' in form-data",
		})
	}

	f, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to open uploaded file",
		})
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	processedLines := 0
	droppedLines := 0

	for scanner.Scan() {
		rawBytes := scanner.Bytes()
		if len(rawBytes) == 0 {
			continue
		}

		payloadCopy := make([]byte, len(rawBytes))
		copy(payloadCopy, rawBytes)

		select {
		case h.eventChan <- models.IngestEvent{
			TenantID: tenantID,
			Source:   source,
			Payload:  payloadCopy,
		}:
			processedLines++
		default:
			droppedLines++
		}
	}

	responseStatus := fiber.StatusAccepted
	if droppedLines > 0 {
		responseStatus = fiber.StatusPartialContent
	}

	return c.Status(responseStatus).JSON(fiber.Map{
		"status":        "batch_queued",
		"lines_queued":  processedLines,
		"lines_dropped": droppedLines,
		"message":       "Logs are queued for processing",
	})
}
