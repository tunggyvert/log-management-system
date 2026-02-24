package handlers

import (
	"log-backend/middleware"
	"log-backend/models"
	"log-backend/services"

	"github.com/gofiber/fiber/v2"
)

type LogHandler struct {
	service services.LogService
}

func NewLogHandler(service services.LogService) *LogHandler {
	return &LogHandler{service: service}
}

func (h *LogHandler) GetDashboard(c *fiber.Ctx) error {

	tenantID := middleware.GetTenantID(c)
	data, err := h.service.GetDashboardData(c.Context(), tenantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch dashboard data"})
	}
	return c.JSON(data)
}

func (h *LogHandler) SearchLogs(c *fiber.Ctx) error {
	var req models.SearchLogRequest

	//push query params to struct
	if err := c.QueryParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid query parameters",
		})
	}
	//ดึง Tenant ID จาก middleware กันไม่ให้ Multi-tenant ป้องกันการดูข้อมูลข้าม บริษัท
	req.TenantID = middleware.GetTenantID(c)

	result, err := h.service.ExploreLogs(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to search logs",
		})
	}
	return c.JSON(result)
}
