package rabbitmq

import amqp "github.com/rabbitmq/amqp091-go"

func PublishRetry(ch *amqp.Channel, msg amqp.Delivery, retryCount int) {
	queue := Retry5s

	headers := msg.Headers
	if headers == nil {
		headers = amqp.Table{}
	}
	headers["x-retry-count"] = retryCount

	ch.Publish(
		RetryExchange,
		queue,
		false,
		false,
		amqp.Publishing{
			Body:        msg.Body,
			Headers:     headers,
			ContentType: msg.ContentType,
		},
	)
}

func PublishDLQ(ch *amqp.Channel, msg amqp.Delivery) {
	ch.Publish(
		DLQExchange,
		RoutingKey,
		false,
		false,
		amqp.Publishing{
			Body:        msg.Body,
			Headers:     msg.Headers,
			ContentType: msg.ContentType,
		},
	)
}
