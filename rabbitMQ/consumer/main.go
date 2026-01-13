package main

import (
	"log"
	"os"
	"os/signal"
	"rabbitmq-demo/connection"
	"syscall"
	"time"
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

	// 3. Khai báo queue (đảm bảo queue tồn tại)
	queueName := "hello_queue"
	q, err := connection.DeclareQueue(ch, queueName)
	if err != nil {
		log.Fatal(err)
	}

	// 4. Set QoS để kiểm soát số lượng message được xử lý đồng thời
	err = ch.Qos(
		5,     // prefetch count = 5 messages cùng lúc
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		log.Fatal("Failed to set QoS:", err)
	}

	// 5. Consume messages
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer tag
		false,  // auto-ack (manual ack để đảm bảo message được xử lý)
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatal("Failed to register a consumer:", err)
	}

	// 6. Tạo channel để nhận signal kết thúc
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("📥 Consumer đang chờ messages từ queue '%s'. Nhấn CTRL+C để thoát", queueName)

	// 7. Goroutine xử lý messages
	go func() {
		for d := range msgs {
			log.Printf("📨 Nhận message: %s", d.Body)
			log.Printf("   ├─ Message ID: %s", d.MessageId)
			log.Printf("   ├─ Timestamp: %s", d.Timestamp.Format("2006-01-02 15:04:05"))
			log.Printf("   └─ Content-Type: %s", d.ContentType)

			// Giả lập xử lý message (thời gian xử lý)
			processingTime := 2 * time.Second
			log.Printf("⏳ Đang xử lý message... (sẽ mất %v)", processingTime)
			time.Sleep(processingTime)

			// Acknowledge message sau khi xử lý xong
			err := d.Ack(false)
			if err != nil {
				log.Printf("❌ Lỗi acknowledge message: %v", err)
			} else {
				log.Printf("✅ Message được xử lý thành công!\n")
			}
		}
	}()

	// 8. Chờ signal để thoát
	<-quit
	log.Println("🛑 Consumer đang dừng...")
}
