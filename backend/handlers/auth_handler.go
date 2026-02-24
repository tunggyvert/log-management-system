package handlers

import (
	"log-backend/models"
	"log-backend/services"
	"log-backend/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	service services.AuthService
}

func NewAuthHandler(service services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid req body",
		})
	}

	if errors := utils.ValidateStruct(&req); errors != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":  "Validation failed",
			"detail": errors,
		})
	}

	token, user, err := h.service.Login(c.UserContext(), req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid username or password", // ปิดบัง Error ลึกๆ เพื่อความปลอดภัย
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Login succesful",
		"token":   token,
		"user":    user,
	})
}
