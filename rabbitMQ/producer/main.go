package main

import (
	"fmt"
	"log"
	"rabbitmq-demo/connection"
	"time"

	"github.com/streadway/amqp"
)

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

	// 3. Khai báo queue
	queueName := "hello_queue"
	_, err = connection.DeclareQueue(ch, queueName)
	if err != nil {
		log.Fatal(err)
	}

	// 4. Gửi messages
	messages := []string{
		"Xin chào từ RabbitMQ!",
		"Message thứ 2",
		"Đây là message thứ 3",
		"RabbitMQ rất mạnh mẽ!",
		"Kết thúc demo",
	}

	fmt.Println("🚀 Bắt đầu gửi messages...")

	for i, msg := range messages {
		// Publish message
		err = ch.Publish(
			"",        // exchange (empty = default)
			queueName, // routing key (queue name)
			false,     // mandatory
			false,     // immediate
			amqp.Publishing{
				ContentType:  "text/plain",
				Body:         []byte(msg),
				DeliveryMode: amqp.Persistent, // Make message persistent
				Timestamp:    time.Now(),
				MessageId:    fmt.Sprintf("msg-%d", i+1),
			})

		if err != nil {
			log.Printf("❌ Lỗi gửi message: %v", err)
			continue
		}

		log.Printf("📤 Gửi message #%d: %s", i+1, msg)
		time.Sleep(1 * time.Second) // Delay để dễ quan sát
	}

	fmt.Println("✅ Hoàn thành gửi tất cả messages!")
}
