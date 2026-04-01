package helper

import (
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	rabbitConn *amqp.Connection
	rabbitChan *amqp.Channel
	rabbitURL  string
	confirmOn  bool
)

// SetRabbitURL allows setting URL from configuration (YAML) at startup
func SetRabbitURL(url string) { rabbitURL = url }

// ensureRabbitInit initializes RabbitMQ connection/channel lazily using env RABBITMQ_URL
// Default: amqp://guest:guest@localhost:5672/
func ensureRabbitInit() error {
	if rabbitConn != nil && rabbitChan != nil && !rabbitConn.IsClosed() {
		return nil
	}

	url := rabbitURL
	fmt.Printf("[RabbitMQ] Dialing %s\n", url)
	conn, err := amqp.Dial(url)
	if err != nil {
		return fmt.Errorf("rabbitmq dial failed: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("rabbitmq channel failed: %w", err)
	}

	rabbitConn = conn
	rabbitChan = ch
	fmt.Printf("[RabbitMQ] Connected and channel opened\n")
	return nil
}

// PublishToQueue declares a queue (idempotent) and publishes a message body
func PublishToQueue(queueName string, body []byte) error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	if rabbitChan == nil {
		return fmt.Errorf("rabbit channel not initialized")
	}
	_, err := rabbitChan.QueueDeclare(
		queueName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("queue declare failed: %w", err)
	}
	return rabbitChan.Publish(
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

// BindQueueWithArgs binds a queue to an exchange with routing key and extra args (e.g., for headers exchange)
func BindQueueWithArgs(queue, exchange, routingKey string, args map[string]interface{}) error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	var table amqp.Table
	if len(args) > 0 {
		table = amqp.Table{}
		for k, v := range args {
			table[k] = v
		}
	}
	return rabbitChan.QueueBind(queue, routingKey, exchange, false, table)
}

// PublishWithHeaders publishes with custom headers (amqp.Table), useful for headers exchange
func PublishWithHeaders(exchange, routingKey string, headers map[string]interface{}, body []byte, persistent bool) error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	deliveryMode := uint8(1)
	if persistent {
		deliveryMode = 2
	}
	var table amqp.Table
	if len(headers) > 0 {
		table = amqp.Table{}
		for k, v := range headers {
			table[k] = v
		}
	}
	return rabbitChan.Publish(exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: deliveryMode,
		Headers:      table,
		Body:         body,
	})
}

// DeclareExchange declares an exchange
func DeclareExchange(name, kind string, durable, autoDelete bool) error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	return rabbitChan.ExchangeDeclare(name, kind, durable, autoDelete, false, false, nil)
}

// DeclareQueue declares a queue
func DeclareQueue(name string, durable, autoDelete bool) error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	_, err := rabbitChan.QueueDeclare(name, durable, autoDelete, false, false, nil)
	return err
}

// BindQueue binds a queue to an exchange with routing key
func BindQueue(queue, exchange, routingKey string) error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	return rabbitChan.QueueBind(queue, routingKey, exchange, false, nil)
}

// Publish publishes to an exchange with routing key
func Publish(exchange, routingKey string, body []byte, persistent bool) error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	deliveryMode := uint8(1)
	if persistent {
		deliveryMode = 2
	}
	return rabbitChan.Publish(exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: deliveryMode,
		Body:         body,
	})
}

// EnablePublisherConfirm enables confirm mode for reliable publish
func EnablePublisherConfirm() error {
	if err := ensureRabbitInit(); err != nil {
		return err
	}
	if confirmOn {
		return nil
	}
	if err := rabbitChan.Confirm(false); err != nil {
		return fmt.Errorf("enable confirm failed: %w", err)
	}
	confirmOn = true
	return nil
}

// PublishConfirm publishes and waits for broker ACK/NACK with timeout
func PublishConfirm(exchange, routingKey string, body []byte, persistent bool, timeoutMs int) error {
	if err := EnablePublisherConfirm(); err != nil {
		return err
	}
	deliveryMode := uint8(1)
	if persistent {
		deliveryMode = 2
	}
	acks := rabbitChan.NotifyPublish(make(chan amqp.Confirmation, 1))
	if err := rabbitChan.Publish(exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: deliveryMode,
		Body:         body,
	}); err != nil {
		return err
	}
	select {
	case c := <-acks:
		if !c.Ack {
			return fmt.Errorf("publish not acknowledged by broker")
		}
		return nil
	case <-time.After(time.Duration(timeoutMs) * time.Millisecond):
		return fmt.Errorf("publish confirm timeout")
	}
}

// Consume starts a consumer on a queue and returns a deliveries channel and cancel function
func Consume(queue, consumer string, autoAck bool, prefetch int) (<-chan amqp.Delivery, func() error, error) {
	if err := ensureRabbitInit(); err != nil {
		return nil, nil, err
	}
	if prefetch > 0 {
		_ = rabbitChan.Qos(prefetch, 0, false)
	}
	msgs, err := rabbitChan.Consume(queue, consumer, autoAck, false, false, false, nil)
	if err != nil {
		return nil, nil, err
	}
	cancel := func() error { return rabbitChan.Cancel(consumer, false) }
	return msgs, cancel, nil
}

// Close gracefully closes channel and connection
func Close() {
	if rabbitChan != nil {
		_ = rabbitChan.Close()
	}
	if rabbitConn != nil {
		_ = rabbitConn.Close()
	}
	rabbitChan = nil
	rabbitConn = nil
}
