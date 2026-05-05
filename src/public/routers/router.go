package routers

import (
	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/okrs-api/middlewares"
	"github.com/BralyVN/okrs-api/properties"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
)

// RegisterRoutesIn is the dependency-injection input for route registration.
type RegisterRoutesIn struct {
	fx.In
	App                  *fiber.App
	MiddlewareProps      *properties.MiddlewaresProperties
	TeamController       *controllers.TeamController
	TeamMemberController *controllers.TeamMemberController
}

// RegisterRoutes registers all application routes.
func RegisterRoutes(p RegisterRoutesIn) {
	api := p.App.Group("/api/v1")

	api.Get("/health", func(c *fiber.Ctx) error {
		return controllers.Success(c, fiber.Map{
			"status":  "OK",
			"service": "okrs-api",
		})
	})

	// Protected routes (require valid JWT)
	protected := api.Group("")
	protected.Use(middlewares.AuthenticateSSO(p.MiddlewareProps))

	// Teams
	teams := protected.Group("/teams")
	teams.Get("/", p.TeamController.List)
	teams.Post("/", p.TeamController.Create)
	teams.Get("/:id", p.TeamController.GetByID)
	teams.Put("/:id", p.TeamController.Update)
	teams.Delete("/:id", p.TeamController.Delete)

	// Team Members
	members := teams.Group("/:teamId/members")
	members.Get("/", p.TeamMemberController.List)
	members.Post("/", p.TeamMemberController.Add)
	members.Delete("/:memberId", p.TeamMemberController.Remove)
}
