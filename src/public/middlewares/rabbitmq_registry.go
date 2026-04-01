package middlewares

import (
	"github.com/BralyVN/okrs-api/bus/rabbitmq/spec"
	"github.com/BralyVN/optima-enduser-backend-adapter/properties/rabbitmq_adapter"
	"go.uber.org/fx"
)

// RegisterConsumersIn is the DI input for RabbitMQ consumers registration.
// It is placed in middlewares because it is part of middleware/event-bus wiring.
type RegisterConsumersIn struct {
	fx.In
	Lifecycle fx.Lifecycle
	Props     *rabbitmq_adapter.Properties

	Consumers []spec.ConsumerSpec `group:"rabbitmq_consumers"`
}

func getConsumers(p RegisterConsumersIn) []spec.ConsumerSpec {
	return p.Consumers
}
