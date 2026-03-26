package broker

func (r *RabbitMQ) Setup() error {
	// first we need to do exchanges
	r.ch.ExchangeDeclare("order-ex", "direct", true, false, false, false, nil)
	r.ch.ExchangeDeclare("retry-ex", "direct", true, false, false, false, nil)
	r.ch.ExchangeDeclare("dlx-ex", "direct", true, false, false, false, nil)


	// now store in the queue

}
