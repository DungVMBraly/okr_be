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
	ProfileController    *controllers.ProfileController
	OKRCycleController     *controllers.OKRCycleController
	ObjectiveController    *controllers.ObjectiveController
	KeyResultController    *controllers.KeyResultController
	KRAssigneeController          *controllers.KRAssigneeController
	ObjectiveAssigneeController   *controllers.ObjectiveAssigneeController
	CascadeController      *controllers.CascadeController
	DashboardController    *controllers.DashboardController
	CheckinController      *controllers.CheckinController
	FinalNoteController    *controllers.FinalNoteController
	AuditLogController     *controllers.AuditLogController
	SnapshotController     *controllers.SnapshotController
	TeamRoleMiddleware     *middlewares.TeamRoleMiddleware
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

	// Profile / Me
	protected.Get("/me", p.ProfileController.GetMe)
	protected.Get("/me/key-results", p.ProfileController.GetMyKeyResults)
	protected.Get("/me/checkins/this-week", p.ProfileController.GetMyCheckinsThisWeek)
	protected.Get("/me/teams", p.ProfileController.GetMyTeams)

	// OKR Cycles
	cycles := protected.Group("/okr-cycles")
	cycles.Get("/", p.OKRCycleController.List)
	cycles.Post("/", middlewares.RequireSystemRole("admin"), p.OKRCycleController.Create)
	cycles.Get("/:id", p.OKRCycleController.GetByID)
	cycles.Put("/:id", middlewares.RequireSystemRole("admin"), p.OKRCycleController.Update)
	cycles.Delete("/:id", middlewares.RequireSystemRole("admin"), p.OKRCycleController.Delete)
	cycles.Post("/:id/transition", middlewares.RequireSystemRole("admin"), p.OKRCycleController.Transition)

	// Objectives
	objectives := protected.Group("/objectives")
	objectives.Post("/", middlewares.RequireSystemRole("admin", "leadership"), p.ObjectiveController.Create)
	objectives.Get("/", p.ObjectiveController.List)
	objectives.Get("/:id", p.ObjectiveController.GetByID)
	objectives.Put("/:id", p.TeamRoleMiddleware.RequireTeamLeadForObjective(), p.ObjectiveController.Update)
	objectives.Delete("/:id", p.TeamRoleMiddleware.RequireTeamLeadForObjective(), p.ObjectiveController.Delete)
	objectives.Post("/:id/cancel", middlewares.RequireSystemRole("admin", "leadership"), p.ObjectiveController.CancelObjective)
	objectives.Post("/:id/key-results", p.KeyResultController.Create)
	objectives.Get("/:id/key-results", p.KeyResultController.List)
	objectives.Post("/:id/assignees", p.ObjectiveAssigneeController.Add)
	objectives.Get("/:id/assignees", p.ObjectiveAssigneeController.List)
	objectives.Delete("/:id/assignees/:assigneeId", p.ObjectiveAssigneeController.Remove)
	objectives.Post("/:id/final-notes", middlewares.RequireSystemRole("admin", "leadership"), p.FinalNoteController.CreateObjectiveNote)
	objectives.Get("/:id/final-notes", p.FinalNoteController.ListObjectiveNotes)
	objectives.Get("/:id/trend", p.DashboardController.GetTrend)
	objectives.Post("/:teamObjId/cascade-links", p.CascadeController.Create)
	objectives.Get("/:teamObjId/cascade-links", p.CascadeController.List)
	objectives.Delete("/:teamObjId/cascade-links/:linkId", p.CascadeController.Delete)

	// Key Results (standalone)
	keyResults := protected.Group("/key-results")
	keyResults.Get("/:id", p.KeyResultController.GetByID)
	keyResults.Put("/:id", p.TeamRoleMiddleware.RequireTeamLeadForKR(), p.KeyResultController.Update)
	keyResults.Delete("/:id", p.TeamRoleMiddleware.RequireTeamLeadForKR(), p.KeyResultController.Delete)
	keyResults.Post("/:id/cancel", middlewares.RequireSystemRole("admin", "leadership"), p.KeyResultController.CancelKR)
	keyResults.Post("/:id/assignees", p.KRAssigneeController.Add)
	keyResults.Get("/:id/assignees", p.KRAssigneeController.List)
	keyResults.Delete("/:id/assignees/:assigneeId", p.KRAssigneeController.Remove)
	keyResults.Post("/:id/checkins", p.TeamRoleMiddleware.RequireAssigneeForCheckin(), p.CheckinController.SubmitCheckin)
	keyResults.Get("/:id/checkins", p.CheckinController.ListCheckins)
	keyResults.Post("/:id/final-notes", p.FinalNoteController.CreateKRNote)
	keyResults.Get("/:id/final-notes", p.FinalNoteController.ListKRNotes)
	keyResults.Get("/:id/cascade-committed", p.CascadeController.GetCommittedObjectivesByKR)

	// Final Note replies
	protected.Post("/final-notes/:id/replies", p.FinalNoteController.CreateReply)

	// Audit Logs
	protected.Get("/audit-logs", p.AuditLogController.List)

	// Final Snapshots
	protected.Get("/final-snapshots/:id", p.SnapshotController.GetSnapshot)

	// Cascade Tree
	protected.Get("/cascade-tree", p.DashboardController.GetCascadeTree)

	// Dashboard
	protected.Get("/dashboard/company", p.DashboardController.GetCompanyDashboard)
	protected.Get("/dashboard/team/:teamId", p.DashboardController.GetTeamDashboard)
	protected.Get("/dashboard/checkin-rate", p.DashboardController.GetCheckinRate)

	// Teams
	teams := protected.Group("/teams")
	teams.Get("/", p.TeamController.List)
	teams.Post("/", middlewares.RequireSystemRole("admin"), p.TeamController.Create)
	teams.Get("/:id", p.TeamController.GetByID)
	teams.Put("/:id", middlewares.RequireSystemRole("admin"), p.TeamController.Update)
	teams.Delete("/:id", middlewares.RequireSystemRole("admin"), p.TeamController.Delete)
	teams.Get("/:id/check-in-cadence", p.TeamController.GetCheckinCadence)

	// Team Members
	members := teams.Group("/:teamId/members")
	members.Get("/", p.TeamMemberController.List)
	members.Post("/", p.TeamMemberController.Add)
	members.Delete("/:memberId", p.TeamMemberController.Remove)
}
