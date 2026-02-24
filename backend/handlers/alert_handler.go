package handlers

import (
	"encoding/json"
	"log-backend/middleware"
	"log-backend/services"

	"github.com/gofiber/fiber/v2"
)

type AlertHandler struct {
	alertService services.AlertService
}

func NewAlertHandler(alertService services.AlertService) *AlertHandler {
	return &AlertHandler{alertService: alertService}
}

// GetAlerts — GET /api/alerts
func (h *AlertHandler) GetAlerts(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing tenant_id"})
	}

	alerts, err := h.alertService.GetAlerts(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get alerts"})
	}

	return c.JSON(fiber.Map{
		"alerts": alerts,
		"total":  len(alerts),
	})
}

// MarkAlertAsRead — PUT /api/alerts/:id/read
func (h *AlertHandler) MarkAlertAsRead(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing tenant_id"})
	}

	alertID := c.Params("id")
	if alertID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing alert ID"})
	}

	err := h.alertService.MarkAsRead(alertID, tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update alert"})
	}

	return c.JSON(fiber.Map{"status": "marked as read"})
}

// GetNotificationRules — GET /api/alerts/notifications
func (h *AlertHandler) GetNotificationRules(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing tenant_id"})
	}

	rules, err := h.alertService.GetNotificationRules(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get notification rules"})
	}

	return c.JSON(fiber.Map{"rules": rules})
}

// CreateNotificationRule — POST /api/alerts/notifications
// Body: {"channel": "email" | "line", "config": {...}}
func (h *AlertHandler) CreateNotificationRule(c *fiber.Ctx) error {
	tenantID := middleware.GetTenantID(c)
	if tenantID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing tenant_id"})
	}

	type request struct {
		Channel string      `json:"channel"`
		Config  interface{} `json:"config"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Channel != "email" && req.Channel != "line" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Channel must be 'email' or 'line'"})
	}

	// Marshal config back to JSON string for storing in JSONB
	configBytes, err := json.Marshal(req.Config)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid config"})
	}

	err = h.alertService.CreateNotificationRule(tenantID, req.Channel, string(configBytes))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create notification rule"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "notification rule created"})
}
