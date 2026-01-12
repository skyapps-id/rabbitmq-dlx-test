package main

import (
	"encoding/json"
	"log"
	"net/http"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/skyapps-id/rabbitmq-dlx-test/rabbitmq"
)

type PublishRequest struct {
	OrderID int `json:"order_id"`
}

func main() {
	// RabbitMQ connection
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

	if err := rabbitmq.Setup(ch); err != nil {
		log.Fatal(err)
	}

	// HTTP handlers
	http.HandleFunc("/publish", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var req PublishRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		body, _ := json.Marshal(req)
		if err := rabbitmq.Publish(ch, body); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("published"))
	})

	http.HandleFunc("/replay-dlq", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		err := rabbitmq.ReplayDLQ(ch, 10)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("DLQ replay started"))
	})

	log.Println("HTTP server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
