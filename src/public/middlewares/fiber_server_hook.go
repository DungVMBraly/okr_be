package middlewares

import (
	"context"

	publicProps "github.com/BralyVN/okrs-api/properties"
	"github.com/gofiber/fiber/v2"
	"github.com/golibs-starter/golib"
	"github.com/golibs-starter/golib/log"
	"go.uber.org/fx"
)

// OnStartFiberServerHook start Fiber HTTP server with optional TLS.
func OnStartFiberServerHook(
	lc fx.Lifecycle,
	app *golib.App,
	fiberApp *fiber.App,
	tls *publicProps.TLSProperties,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			addr := ":8080"
			log.Infof("Fiber application will be served at %s. Service name: %s, service path: %s",
				addr, app.Name(), app.Path())
			go func() {
				if tls.Enabled {
					if err := fiberApp.ListenTLS(addr, tls.CertFile, tls.KeyFile); err != nil {
						log.Errorf("Could not serve HTTPS request at %s, error [%v]", addr, err)
					}
				} else {
					if err := fiberApp.Listen(addr); err != nil {
						log.Errorf("Could not serve HTTP request at %s, error [%v]", addr, err)
					}
				}
				log.Infof("Stopped Fiber HTTP Server %s", addr)
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Infof("Shutting down Fiber HTTP Server")
			return fiberApp.Shutdown()
		},
	})
}
