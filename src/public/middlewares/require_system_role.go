package middlewares

import (
	"github.com/BralyVN/optima-enduser-backend-core/share"
	"github.com/gofiber/fiber/v2"
)

// RequireSystemRole returns a middleware that only allows requests from users
// whose system role is in the provided list. Admins always pass through.
func RequireSystemRole(roles ...string) fiber.Handler {
	allowedSet := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowedSet[r] = true
	}
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(map[string]interface{})
		if !ok || claims == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "unauthorized",
			})
		}
		systemRole := share.GetSystemRole(claims)
		if systemRole == share.SystemRoleAdmin {
			return c.Next()
		}
		if allowedSet[systemRole] {
			return c.Next()
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error":   "insufficient permissions",
		})
	}
}
