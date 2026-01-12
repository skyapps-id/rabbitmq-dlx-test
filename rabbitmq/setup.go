package rabbitmq

import amqp "github.com/rabbitmq/amqp091-go"

func Setup(ch *amqp.Channel) error {
	// exchanges
	ch.ExchangeDeclare(MainExchange, "direct", true, false, false, false, nil)
	ch.ExchangeDeclare(RetryExchange, "direct", true, false, false, false, nil)
	ch.ExchangeDeclare(DLQExchange, "direct", true, false, false, false, nil)

	// main queue
	ch.QueueDeclare(MainQueue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": DLQExchange,
	})
	ch.QueueBind(MainQueue, RoutingKey, MainExchange, false, nil)

	// retry queues
	declareRetry(ch, Retry5s, 5000)

	// dlq
	ch.QueueDeclare(DLQQueue, true, false, false, false, nil)
	ch.QueueBind(DLQQueue, RoutingKey, DLQExchange, false, nil)

	return nil
}

func declareRetry(ch *amqp.Channel, name string, ttl int32) {
	args := amqp.Table{
		"x-message-ttl":             ttl,
		"x-dead-letter-exchange":    MainExchange,
		"x-dead-letter-routing-key": RoutingKey,
	}

	ch.QueueDeclare(name, true, false, false, false, args)
	ch.QueueBind(name, name, RetryExchange, false, nil)
}
