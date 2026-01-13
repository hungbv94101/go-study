package main

import (
	"fmt"
	"log"
	"rabbitmq-demo/connection"
	"time"

	"github.com/streadway/amqp"
)

// Fanout Exchange Demo - Broadcast message đến tất cả queues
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

	// 3. Khai báo Fanout Exchange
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

	log.Printf("✅ Fanout Exchange '%s' được tạo", exchangeName)

	// 4. Gửi broadcast messages
	messages := []string{
		"🚨 ALERT: Hệ thống khởi động",
		"ℹ️ INFO: Ứng dụng đang chạy bình thường",
		"⚠️ WARNING: CPU usage cao",
		"❌ ERROR: Kết nối database bị lỗi",
		"✅ INFO: Đã khôi phục kết nối",
	}

	fmt.Println("📡 Bắt đầu broadcast messages...")

	for i, msg := range messages {
		// Publish đến exchange (không chỉ định queue)
		err = ch.Publish(
			exchangeName, // exchange
			"",           // routing key (ignored for fanout)
			false,        // mandatory
			false,        // immediate
			amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(msg),
				Timestamp:   time.Now(),
				MessageId:   fmt.Sprintf("broadcast-%d", i+1),
			})

		if err != nil {
			log.Printf("❌ Lỗi broadcast message: %v", err)
			continue
		}

		log.Printf("📡 Broadcast #%d: %s", i+1, msg)
		time.Sleep(2 * time.Second)
	}

	fmt.Println("✅ Hoàn thành broadcast!")
}
