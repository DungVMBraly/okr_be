package middlewares

import (
	"context"

	"github.com/BralyVN/okrs-api/bus/rabbitmq/spec"
	"github.com/BralyVN/optima-enduser-backend-core/share/helper"
	"github.com/golibs-starter/golib/log"
	"go.uber.org/fx"
)

// RegisterConsumers wires up consumers using fx lifecycle
func RegisterConsumers(p RegisterConsumersIn) {
	if p.Props == nil || !p.Props.Enabled || p.Props.URL == "" {
		log.Infof("[EventBus] RabbitMQ disabled or URL empty. Skipping consumers (enabled=%v url=%q)", p.Props != nil && p.Props.Enabled, func() string {
			if p.Props == nil {
				return ""
			}
			return p.Props.URL
		}())
		return
	}

	consumersList := getConsumers(p)
	if len(consumersList) == 0 {
		return
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Infof("[EventBus] Starting %d consumers", len(consumersList))
			for _, c := range consumersList {
				if err := helper.DeclareQueue(c.Queue, true, false); err != nil {
					log.Warnf("[EventBus] declare queue %s failed: %v", c.Queue, err)
					continue
				}
				msgs, _, err := helper.Consume(c.Queue, c.Consumer, c.AutoAck, c.Prefetch)
				if err != nil {
					log.Warnf("[EventBus] consume %s failed: %v", c.Queue, err)
					continue
				}
				log.Infof("[EventBus] Consumer started: queue=%s consumer=%s", c.Queue, c.Consumer)
				go func(spec spec.ConsumerSpec) {
					for m := range msgs {
						if err := spec.Handler(m.Body); err != nil {
							log.Warnf("[EventBus] handler error on %s: %v", spec.Queue, err)
							if !spec.AutoAck {
								_ = m.Nack(false, true) // requeue=true: chỉ dừng khi xử lý thành công
							}
							continue
						}
						if !spec.AutoAck {
							_ = m.Ack(false)
						}
					}
				}(c)
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			helper.Close()
			return nil
		},
	})
}
