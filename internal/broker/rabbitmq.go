package broker

import amqp "github.com/rabbitmq/amqp091-go"

type RabbitMQ struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func New(amqpURL string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &RabbitMQ{
		conn: conn,
		ch:   ch,
	}, nil
}

func (r *RabbitMQ) Publish(exchange, routingKey string, msg amqp.Publishing) error {
	return r.ch.Publish(exchange, routingKey, false, false, msg)
}

func (r *RabbitMQ) Consume(queue string) (<-chan amqp.Delivery, error) {
	return r.ch.Consume(queue, "", false, false, false, false, nil)
}

// Need to know why we are doing this?
func (r *RabbitMQ) Qos(prefetch int) error {
	return r.ch.Qos(prefetch, 0, false)
}

func (r *RabbitMQ) Close() error {
	r.ch.Close()
	return r.conn.Close()
}
