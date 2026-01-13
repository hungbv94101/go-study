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
	// Lấy subscriber name từ command line
	subscriberName := "default"
	if len(os.Args) > 1 {
		subscriberName = os.Args[1]
	}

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

	// 3. Khai báo Exchange (đảm bảo tồn tại)
	exchangeName := "logs_fanout"
	err = ch.ExchangeDeclare(
		exchangeName, // name
		"fanout",     // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		log.Fatal("Failed to declare exchange:", err)
	}

	// 4. Tạo temporary queue (exclusive)
	q, err := ch.QueueDeclare(
		"",    // name (empty = auto-generated)
		false, // durable
		false, // delete when unused
		true,  // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		log.Fatal("Failed to declare queue:", err)
	}

	// 5. Bind queue với exchange
	err = ch.QueueBind(
		q.Name,       // queue name
		"",           // routing key (ignored for fanout)
		exchangeName, // exchange
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Failed to bind queue:", err)
	}

	log.Printf("✅ Subscriber '%s' đã kết nối queue '%s'", subscriberName, q.Name)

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

	fmt.Printf("📻 [%s] Đang lắng nghe broadcast messages. Nhấn CTRL+C để thoát\n", subscriberName)

	// 8. Process messages
	go func() {
		for d := range msgs {
			fmt.Printf("📻 [%s] %s\n", subscriberName, d.Body)
		}
	}()

	// 9. Chờ signal để thoát
	<-quit
	fmt.Printf("🛑 [%s] Subscriber đang dừng...\n", subscriberName)
}
