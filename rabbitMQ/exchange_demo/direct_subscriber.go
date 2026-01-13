package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"rabbitmq-demo/connection"
	"syscall"
)

func main() {
	// Lấy severities từ command line
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s [info] [warning] [error]\n", os.Args[0])
		os.Exit(1)
	}
	severities := os.Args[1:]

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

	// 3. Khai báo Exchange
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

	// 4. Tạo exclusive queue
	q, err := ch.QueueDeclare(
		"",    // name (auto-generated)
		false, // durable
		false, // delete when unused
		true,  // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		log.Fatal("Failed to declare queue:", err)
	}

	// 5. Bind queue với từng severity
	for _, severity := range severities {
		log.Printf("Binding queue %s to exchange %s with routing key %s", q.Name, exchangeName, severity)
		err = ch.QueueBind(
			q.Name,       // queue name
			severity,     // routing key
			exchangeName, // exchange
			false,
			nil,
		)
		if err != nil {
			log.Fatal("Failed to bind queue:", err)
		}
	}

	// 6. Consume messages
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatal("Failed to register consumer:", err)
	}

	// 7. Signal handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	fmt.Printf("📥 [*] Waiting for logs with severities: %v. To exit press CTRL+C\n", severities)

	// 8. Process messages
	go func() {
		for d := range msgs {
			fmt.Printf("📨 [x] [%s] %s\n", d.RoutingKey, d.Body)
		}
	}()

	// 9. Chờ signal để thoát
	<-quit
	fmt.Println("🛑 Subscriber đang dừng...")
}
