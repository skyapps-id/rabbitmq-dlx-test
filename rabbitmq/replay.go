package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ReplayDLQ replay message dari DLQ ke main queue
// limit = jumlah maksimal message yg direplay
func ReplayDLQ(ch *amqp.Channel, limit int) error {
	for i := 0; i < limit; i++ {
		msg, ok, err := ch.Get(DLQQueue, false)
		if err != nil {
			return fmt.Errorf("get dlq message failed: %w", err)
		}
		if !ok {
			// DLQ kosong
			break
		}

		err = ch.Publish(
			MainExchange,
			RoutingKey,
			false,
			false,
			amqp.Publishing{
				Body:        msg.Body,
				ContentType: msg.ContentType,
				Headers:     amqp.Table{"x-retry-count": 0},
			},
		)
		if err != nil {
			return fmt.Errorf("publish replay failed: %w", err)
		}

		msg.Ack(false)
	}
	return nil
}
