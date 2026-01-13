package main

import (
	"log"
	"os"
	"rabbitmq-demo/connection"
	"strings"

	"github.com/streadway/amqp"
)

// Direct Exchange Demo - Routing theo severity level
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

	// 3. Khai báo Direct Exchange
	exchangeName := "direct_logs"
	err = ch.ExchangeDeclare(
		exchangeName, // name
		"direct",     // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		log.Fatal("Failed to declare exchange:", err)
	}

	// 4. Lấy severity và message từ command line
	severity := severityFrom(os.Args)
	body := bodyFrom(os.Args)

	// 5. Publish message với routing key = severity
	err = ch.Publish(
		exchangeName, // exchange
		severity,     // routing key
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(body),
		})

	if err != nil {
		log.Fatal("Failed to publish message:", err)
	}

	log.Printf("📤 [x] Sent [%s] %s", severity, body)
}

func severityFrom(args []string) string {
	var s string
	if len(args) < 2 || os.Args[1] == "" {
		s = "info"
	} else {
		s = os.Args[1]
	}
	return s
}

func bodyFrom(args []string) string {
	var s string
	if len(args) < 3 || os.Args[2] == "" {
		s = "Hello World!"
	} else {
		s = strings.Join(args[2:], " ")
	}
	return s
}
