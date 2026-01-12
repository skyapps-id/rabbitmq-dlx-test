package rabbitmq

import amqp "github.com/rabbitmq/amqp091-go"

func Publish(ch *amqp.Channel, body []byte) error {
	return ch.Publish(
		MainExchange,
		RoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Headers:     amqp.Table{"x-retry-count": 0},
		},
	)
}
