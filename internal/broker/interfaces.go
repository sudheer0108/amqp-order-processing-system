package broker

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

type Broker interface {
	Publish(exchange, key string, msg amqp.Publishing) error
	Consume(queue string) (<-chan amqp.Delivery, error)
	Qos(prefetch int) error
	Setup() error
	Close() error
}
