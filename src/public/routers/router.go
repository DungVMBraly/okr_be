package routers

import (
	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/okrs-api/properties"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
)

// RegisterRoutesIn is the dependency-injection input for route registration.
type RegisterRoutesIn struct {
	fx.In
	App             *fiber.App
	MiddlewareProps *properties.MiddlewaresProperties
}

// RegisterRoutes registers all application routes.
// Extend this function as you add new controllers and features.
func RegisterRoutes(p RegisterRoutesIn) {
	api := p.App.Group("/v1/api")

	// =============================================================
	// Example: health check endpoint (no auth required)
	// =============================================================
	api.Get("/health", func(c *fiber.Ctx) error {
		return controllers.Success(c, fiber.Map{
			"status":  "OK",
			"service": "backend-base",
		})
	})

	// =============================================================
	// Example: public route group (auth is optional / TryAuthenticateSSO)
	// =============================================================
	// public := api.Group("/public")

	// =============================================================
	// Example: authenticated route group (all routes require valid JWT)
	// =============================================================
	// protected := api.Group("/protected")
	// protected.Use(middlewares.AuthenticateSSO(p.MiddlewareProps))

	// =============================================================
	// Add your own route groups here, e.g.:
	// users := protected.Group("/users")
	// users.Get("/", yourController.ListUsers)
	// users.Post("/", yourController.CreateUser)
	// =============================================================
}
