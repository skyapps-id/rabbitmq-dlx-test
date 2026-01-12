package rabbitmq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Consume(ch *amqp.Channel) error {
	msgs, err := ch.Consume(
		MainQueue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	for msg := range msgs {
		retryCount := getRetryCount(msg.Headers)

		err := HandleMessage(msg.Body)
		if err == nil {
			msg.Ack(false)
			continue
		}

		log.Printf("process failed retry=%d err=%v", retryCount, err)

		if retryCount >= MaxRetry {
			PublishDLQ(ch, msg)
			msg.Ack(false)
			continue
		}

		PublishRetry(ch, msg, retryCount+1)
		msg.Ack(false)
	}

	return nil
}

func getRetryCount(headers amqp.Table) int {
	if headers == nil {
		return 0
	}

	if val, ok := headers["x-retry-count"]; ok {
		switch v := val.(type) {
		case int32:
			return int(v)
		case int:
			return v
		}
	}
	return 0
}
