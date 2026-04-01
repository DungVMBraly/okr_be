package spec

// MessageHandler is a function that processes a raw message body.
// Return an error if processing fails – the consumer will Nack (requeue) on failure.
type MessageHandler func(body []byte) error

// ConsumerSpec describes a RabbitMQ consumer to be registered at startup.
type ConsumerSpec struct {
	// Queue is the name of the queue to consume from.
	Queue string
	// Consumer is a unique consumer tag for this consumer.
	Consumer string
	// AutoAck – if true, messages are auto-acknowledged on delivery.
	// If false, you must manually Ack/Nack after processing.
	AutoAck bool
	// Prefetch sets the QoS prefetch count (0 = unlimited).
	Prefetch int
	// Handler is the function invoked for each incoming message.
	Handler MessageHandler
}
