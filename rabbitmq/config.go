package rabbitmq

const (
	MainExchange  = "order.exchange"
	RetryExchange = "order.retry.exchange"
	DLQExchange   = "order.dlq.exchange"

	MainQueue = "order.queue"
	DLQQueue  = "order.dlq"

	Retry5s  = "order.retry.5s"
	Retry30s = "order.retry.30s"

	RoutingKey = "order"

	MaxRetry = 3
)
