package main

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/skyapps-id/rabbitmq-dlx-test/rabbitmq"
)

func main() {
	conn, err := amqp.Dial("amqp://admin:password@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	// setup topology
	if err := rabbitmq.Setup(ch); err != nil {
		log.Fatal(err)
	}

	log.Println("consumer started...")
	if err := rabbitmq.Consume(ch); err != nil {
		log.Fatal(err)
	}
}
