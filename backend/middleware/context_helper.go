package middleware

import "github.com/gofiber/fiber/v2"

func GetTenantID(c *fiber.Ctx) string {
	if val, ok := c.Locals(LocalsTenantID).(string); ok {
		return val
	}
	return ""
}

func GetUserRole(c *fiber.Ctx) string {
	if val, ok := c.Locals(LocalsRole).(string); ok {
		return val
	}
	return ""
}
