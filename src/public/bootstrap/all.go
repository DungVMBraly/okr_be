package bootstrap

import (
	"fmt"

	_ "github.com/BralyVN/okrs-api/docs"
	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/okrs-api/middlewares"
	publicProps "github.com/BralyVN/okrs-api/properties"
	"github.com/BralyVN/okrs-api/routers"
	adapter "github.com/BralyVN/optima-enduser-backend-adapter"
	"github.com/BralyVN/optima-enduser-backend-adapter/properties/rabbitmq_adapter"
	"github.com/BralyVN/optima-enduser-backend-adapter/properties/redis_adapter"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/BralyVN/optima-enduser-backend-core/share/helper"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/golibs-starter/golib"
	golibdata "github.com/golibs-starter/golib-data"
	"github.com/golibs-starter/golib/log"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

// Version info – set at build time via ldflags
var Version, CommitHash, BuildTime string

// All wires up all base infrastructure dependencies.
// Add your own module providers here as you build out features.
func All() fx.Option {
	return fx.Options(
		// --- golib app foundation ---
		golib.AppOpt(),
		golib.PropertiesOpt(),
		fx.Provide(log.NewZapLogger),
		golib.LoggingOpt(),
		golib.EventOpt(),
		golib.BuildInfoOpt(Version, CommitHash, BuildTime),
		golib.HttpClientOpt(),

		// --- Properties ---
		// Properties must use golib.ProvideProps() (not fx.Provide()) so they are
		// registered in the "properties" group and included in NewPropertiesLoader.
		golib.ProvideProps(publicProps.NewSwaggerProperties),
		golib.ProvideProps(publicProps.NewTLSProperties),
		golib.ProvideProps(publicProps.NewMiddlewaresProperties),
		fx.Provide(rabbitmq_adapter.NewProperties),
		fx.Provide(redis_adapter.NewRedisProperties),

		// --- Database ---
		golibdata.DatasourceOpt(),

		// --- Fiber app ---
		fx.Provide(newFiberApp),

		// --- RabbitMQ helpers (lazy-init from properties) ---
		fx.Invoke(func(props *rabbitmq_adapter.Properties) {
			if props != nil && props.Enabled && props.URL != "" {
				helper.SetRabbitURL(props.URL)
			}
		}),

		// --- Redis helper (lazy-init from properties) ---
		fx.Invoke(func(props *redis_adapter.Properties) {
			if props != nil && props.Enabled {
				addr := fmt.Sprintf("%s:%d", props.Host, props.Port)
				helper.InitRedis(addr, props.Password, props.DB)
			}
		}),

		// --- DB Migrations ---
		fx.Invoke(func(db *gorm.DB) error { return adapter.Migrate(db) }),

		// --- Team feature ---
		fx.Provide(func(db *gorm.DB) port.ITeamRepository {
			return adapter.NewTeamRepository(db)
		}),
		fx.Provide(controllers.NewTeamController),

		// --- Team Member feature ---
		fx.Provide(func(db *gorm.DB) port.ITeamMemberRepository {
			return adapter.NewTeamMemberRepository(db)
		}),
		fx.Provide(controllers.NewTeamMemberController),

		// --- Profile feature ---
		fx.Provide(controllers.NewProfileController),

		// --- Audit Log feature ---
		fx.Provide(func(db *gorm.DB) port.IAuditLogRepository {
			return adapter.NewAuditLogRepository(db)
		}),

		// --- Final Snapshot feature ---
		fx.Provide(func(db *gorm.DB) port.IFinalSnapshotRepository {
			return adapter.NewFinalSnapshotRepository(db)
		}),
		fx.Provide(controllers.NewSnapshotController),

		// --- OKR Cycle feature ---
		fx.Provide(func(db *gorm.DB) port.IOKRCycleRepository {
			return adapter.NewOKRCycleRepository(db)
		}),
		fx.Provide(controllers.NewOKRCycleController),

		// --- Objective feature ---
		fx.Provide(func(db *gorm.DB) port.IObjectiveRepository {
			return adapter.NewObjectiveRepository(db)
		}),
		fx.Provide(controllers.NewObjectiveController),

		// --- Key Result feature ---
		fx.Provide(func(db *gorm.DB) port.IKeyResultRepository {
			return adapter.NewKeyResultRepository(db)
		}),
		fx.Provide(controllers.NewKeyResultController),

		// --- KR Assignee feature ---
		fx.Provide(func(db *gorm.DB) port.IKRAssigneeRepository {
			return adapter.NewKRAssigneeRepository(db)
		}),
		fx.Provide(controllers.NewKRAssigneeController),

		// --- Objective Assignee feature ---
		fx.Provide(func(db *gorm.DB) port.IObjectiveAssigneeRepository {
			return adapter.NewObjectiveAssigneeRepository(db)
		}),
		fx.Provide(controllers.NewObjectiveAssigneeController),

		// --- Cascade Link feature ---
		fx.Provide(func(db *gorm.DB, objRepo port.IObjectiveRepository) port.ICascadeRepository {
			return adapter.NewCascadeRepository(db, objRepo)
		}),
		fx.Provide(controllers.NewCascadeController),

		// --- Dashboard feature ---
		fx.Provide(func(db *gorm.DB) port.IDashboardRepository {
			return adapter.NewDashboardRepository(db)
		}),
		fx.Provide(controllers.NewDashboardController),

		// --- Checkin feature ---
		fx.Provide(func(db *gorm.DB) port.ICheckinRepository {
			return adapter.NewCheckinRepository(db)
		}),
		fx.Provide(controllers.NewCheckinController),

		// --- Final Note feature ---
		fx.Provide(func(db *gorm.DB) port.IFinalNoteRepository {
			return adapter.NewFinalNoteRepository(db)
		}),
		fx.Provide(controllers.NewFinalNoteController),

		// --- Audit Log Controller ---
		fx.Provide(controllers.NewAuditLogController),

		// --- Team Role Middleware ---
		fx.Provide(middlewares.NewTeamRoleMiddleware),

		// --- RabbitMQ consumers ---
		fx.Invoke(middlewares.RegisterConsumers),

		// --- HTTP Server + Middlewares + Routes ---
		fx.Invoke(RegisterFiberMiddlewares),
		fx.Invoke(routers.RegisterRoutes),
		fx.Invoke(middlewares.RegisterSwagger),
		fx.Invoke(middlewares.OnStartFiberServerHook),
	)
}

// newFiberApp creates and configures the Fiber application.
func newFiberApp() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "API",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		},
	})

	// Global middlewares
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))

	// Health check (no auth)
	app.Get("/actuator/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "UP"})
	})

	return app
}

// RegisterFiberMiddlewares applies global middlewares to the Fiber app.
func RegisterFiberMiddlewares(
	app *fiber.App,
	middlewaresProps *publicProps.MiddlewaresProperties,
) {
	app.Use(middlewares.CORSMiddleware())
	app.Use(middlewares.TryAuthenticateSSO(middlewaresProps))

	log.Infof("Fiber middlewares registered")
}
