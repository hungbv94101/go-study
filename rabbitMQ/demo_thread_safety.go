package main

import (
	"fmt"
	"log"
	"rabbitmq-demo/connection"
	"sync"

	"github.com/streadway/amqp"
)

func main() {
	fmt.Println("⚠️  DEMO: Thread Safety Issues với Shared Channel")

	conn, err := connection.GetRabbitMQConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// ❌ KHÔNG AN TOÀN: Share 1 channel giữa nhiều goroutines
	unsafeChannel, err := connection.CreateChannel(conn)
	if err != nil {
		log.Fatal(err)
	}
	defer unsafeChannel.Close()

	queueName := "thread_safety_test"
	_, err = connection.DeclareQueue(unsafeChannel, queueName)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("❌ Demo: Concurrent access to SAME channel (có thể bị race condition)")

	var wg sync.WaitGroup
	numConcurrentSends := 50

	// Gửi đồng thời từ nhiều goroutines vào CÙNG channel
	for i := 0; i < numConcurrentSends; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// CONCURRENT ACCESS - CÓ THỂ GÂY RACE CONDITION
			err := unsafeChannel.Publish("", queueName, false, false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(fmt.Sprintf("Unsafe message %d", id)),
					MessageId:   fmt.Sprintf("unsafe-%d", id),
				})

			if err != nil {
				log.Printf("❌ Unsafe send %d failed: %v", id, err)
			} else {
				fmt.Printf("📤 Unsafe send %d: OK\n", id)
			}
		}(i)
	}

	wg.Wait()

	// ✅ AN TOÀN: Mỗi goroutine có channel riêng
	fmt.Println("\n✅ Demo: Each goroutine gets OWN channel (thread-safe)")

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// MỖI GOROUTINE TẠO CHANNEL RIÊNG
			safeChannel, err := connection.CreateChannel(conn)
			if err != nil {
				log.Printf("❌ Failed to create safe channel %d: %v", id, err)
				return
			}
			defer safeChannel.Close()

			err = safeChannel.Publish("", queueName, false, false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(fmt.Sprintf("Safe message %d", id)),
					MessageId:   fmt.Sprintf("safe-%d", id),
				})

			if err != nil {
				log.Printf("❌ Safe send %d failed: %v", id, err)
			} else {
				fmt.Printf("📤 Safe send %d: OK\n", id)
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("\n📊 Kết luận Thread Safety:")
	fmt.Println("   ❌ 1 channel + nhiều goroutines = RACE CONDITION")
	fmt.Println("   ✅ 1 channel/goroutine = THREAD SAFE")
	fmt.Println("   ⚡ Performance: Separate channels tốt hơn")
}
