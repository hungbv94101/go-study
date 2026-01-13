package main

import (
	"log"
	"os"
	"rabbitmq-demo/connection"
	"strings"

	"github.com/streadway/amqp"
)

// Work Queue Pattern: Phân phối tasks cho nhiều workers
func main() {
	// 1. Kết nối đến RabbitMQ
	conn, err := connection.GetRabbitMQConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// 2. Tạo channel
	ch, err := connection.CreateChannel(conn)
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	// 3. Khai báo queue cho work queue
	queueName := "task_queue"
	q, err := connection.DeclareQueue(ch, queueName)
	if err != nil {
		log.Fatal(err)
	}

	// 4. Lấy message từ command line arguments
	body := bodyFrom(os.Args)

	// 5. Publish task
	err = ch.Publish(
		"",     // exchange
		q.Name, // routing key
		false,  // mandatory
		false,  // immediate
		amqp.Publishing{
			ContentType:  "text/plain",
			Body:         []byte(body),
			DeliveryMode: amqp.Persistent, // Make message persistent
		})

	if err != nil {
		log.Fatal("Failed to publish a message:", err)
	}

	log.Printf("📤 [x] Sent task: %s", body)
}

// Hàm helper để lấy message từ command line
func bodyFrom(args []string) string {
	var s string
	if len(args) < 2 || os.Args[1] == "" {
		s = "Hello World!"
	} else {
		s = strings.Join(args[1:], " ")
	}
	return s
}
