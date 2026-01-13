package main

import (
	"bytes"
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

	// 3. Khai báo queue
	queueName := "task_queue"
	q, err := connection.DeclareQueue(ch, queueName)
	if err != nil {
		log.Fatal(err)
	}

	// 4. Set QoS - chỉ xử lý 1 task tại một thời điểm
	err = ch.Qos(
		1,     // prefetch count - worker chỉ nhận 1 task chưa được ack
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		log.Fatal("Failed to set QoS:", err)
	}

	// 5. Consume messages
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		false,  // auto-ack = false (manual ack)
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatal("Failed to register a consumer:", err)
	}

	// 6. Signal handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("🔧 [*] Worker đang chờ tasks. Để thoát nhấn CTRL+C")

	// 7. Process messages
	go func() {
		for d := range msgs {
			log.Printf("📋 [x] Nhận task: %s", d.Body)

			// Giả lập thời gian xử lý task (dựa vào số dấu '.' trong message)
			dotCount := bytes.Count(d.Body, []byte("."))
			t := time.Duration(dotCount)
			time.Sleep(t * time.Second)

			log.Printf("✅ [x] Hoàn thành task")

			// Acknowledge task đã hoàn thành
			d.Ack(false)
		}
	}()

	// 8. Chờ signal để thoát
	<-quit
	log.Println("🛑 Worker đang dừng...")
}
