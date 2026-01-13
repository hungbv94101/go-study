package main

import (
	"fmt"
	"log"
	"rabbitmq-demo/connection"
	"sync"
	"time"

	"github.com/streadway/amqp"
)

func main() {
	fmt.Println("🔬 So sánh: Go Channels vs RabbitMQ Message Queue")
	fmt.Println("=" * 60)

	// =============================================================
	// PHẦN 1: GO CHANNELS - Producer-Consumer Pattern
	// =============================================================
	fmt.Println("\n🏠 PHẦN 1: GO CHANNELS (In-Process)")

	// Tạo buffered channel
	messageChannel := make(chan string, 5) // Buffer = 5 messages
	var wg sync.WaitGroup

	// Producer goroutine
	go func() {
		defer close(messageChannel)
		for i := 1; i <= 10; i++ {
			message := fmt.Sprintf("Go Channel Message %d", i)
			messageChannel <- message // Gửi vào channel
			fmt.Printf("📤 [Go Producer] Sent: %s\n", message)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Consumer goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for message := range messageChannel { // Nhận từ channel
			fmt.Printf("📥 [Go Consumer] Received: %s\n", message)
			time.Sleep(200 * time.Millisecond) // Simulate processing
		}
	}()

	wg.Wait()
	fmt.Println("✅ Go Channels demo hoàn thành!")

	// =============================================================
	// PHẦN 2: RABBITMQ - Message Queue
	// =============================================================
	fmt.Println("\n🌐 PHẦN 2: RABBITMQ MESSAGE QUEUE (Distributed)")

	// Kết nối RabbitMQ
	conn, err := connection.GetRabbitMQConnection()
	if err != nil {
		log.Printf("❌ Không kết nối được RabbitMQ: %v", err)
		fmt.Println("⚠️  Chạy 'rabbitmq-server' trước để test RabbitMQ!")
		return
	}
	defer conn.Close()

	queueName := "comparison_queue"

	// RabbitMQ Producer
	wg.Add(1)
	go func() {
		defer wg.Done()

		ch, err := connection.CreateChannel(conn)
		if err != nil {
			log.Printf("❌ Producer channel error: %v", err)
			return
		}
		defer ch.Close()

		_, err = connection.DeclareQueue(ch, queueName)
		if err != nil {
			log.Printf("❌ Queue declare error: %v", err)
			return
		}

		for i := 1; i <= 10; i++ {
			message := fmt.Sprintf("RabbitMQ Message %d", i)

			start := time.Now()
			err := ch.Publish("", queueName, false, false,
				amqp.Publishing{
					ContentType:  "text/plain",
					Body:         []byte(message),
					DeliveryMode: amqp.Persistent, // Persistent!
				})

			latency := time.Since(start)

			if err != nil {
				log.Printf("❌ RabbitMQ publish failed: %v", err)
			} else {
				fmt.Printf("📤 [RabbitMQ Producer] Sent: %s (latency: %v)\n", message, latency)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// RabbitMQ Consumer
	wg.Add(1)
	go func() {
		defer wg.Done()

		ch, err := connection.CreateChannel(conn)
		if err != nil {
			log.Printf("❌ Consumer channel error: %v", err)
			return
		}
		defer ch.Close()

		q, err := connection.DeclareQueue(ch, queueName)
		if err != nil {
			log.Printf("❌ Queue declare error: %v", err)
			return
		}

		msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
		if err != nil {
			log.Printf("❌ Consume error: %v", err)
			return
		}

		timeout := time.After(5 * time.Second) // Timeout after 5s
		for {
			select {
			case d, ok := <-msgs:
				if !ok {
					return
				}

				start := time.Now()
				fmt.Printf("📥 [RabbitMQ Consumer] Received: %s\n", d.Body)

				// Simulate processing
				time.Sleep(200 * time.Millisecond)

				// Acknowledge
				d.Ack(false)

				latency := time.Since(start)
				fmt.Printf("   └─ Processed in %v\n", latency)

			case <-timeout:
				fmt.Println("⏰ RabbitMQ consumer timeout")
				return
			}
		}
	}()

	wg.Wait()
	fmt.Println("✅ RabbitMQ demo hoàn thành!")

	// =============================================================
	// PHẦN 3: PERFORMANCE BENCHMARK
	// =============================================================
	fmt.Println("\n⚡ PHẦN 3: PERFORMANCE COMPARISON")

	benchmarkGoChannels()
	benchmarkRabbitMQ(conn)
}

func benchmarkGoChannels() {
	fmt.Println("\n📊 Benchmark: Go Channels")

	ch := make(chan int, 1000)
	messageCount := 10000

	start := time.Now()

	// Producer
	go func() {
		defer close(ch)
		for i := 0; i < messageCount; i++ {
			ch <- i
		}
	}()

	// Consumer
	for range ch {
		// Just consume
	}

	duration := time.Since(start)
	throughput := float64(messageCount) / duration.Seconds()

	fmt.Printf("   ⚡ %d messages trong %v", messageCount, duration)
	fmt.Printf("   📈 Throughput: %.0f messages/second\n", throughput)
}

func benchmarkRabbitMQ(conn *amqp.Connection) {
	if conn == nil {
		fmt.Println("📊 Benchmark: RabbitMQ - SKIPPED (no connection)")
		return
	}

	fmt.Println("\n📊 Benchmark: RabbitMQ")

	ch, err := connection.CreateChannel(conn)
	if err != nil {
		fmt.Printf("❌ Benchmark channel error: %v\n", err)
		return
	}
	defer ch.Close()

	queueName := "benchmark_queue"
	connection.DeclareQueue(ch, queueName)

	messageCount := 1000 // Ít hơn vì RabbitMQ chậm hơn

	start := time.Now()

	// Producer
	for i := 0; i < messageCount; i++ {
		ch.Publish("", queueName, false, false,
			amqp.Publishing{
				ContentType: "text/plain",
				Body:        []byte(fmt.Sprintf("msg-%d", i)),
			})
	}

	duration := time.Since(start)
	throughput := float64(messageCount) / duration.Seconds()

	fmt.Printf("   ⚡ %d messages trong %v", messageCount, duration)
	fmt.Printf("   📈 Throughput: %.0f messages/second\n", throughput)
}
