package main

import (
	"fmt"
	"log"
	"rabbitmq-demo/connection"
	"sync"

	"github.com/streadway/amqp"
)

func main() {
	fmt.Println("🧪 DEMO: Producer với Multiple Goroutines")

	conn, err := connection.GetRabbitMQConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	queueName := "concurrent_producer_test"

	// Tạo queue trước
	tempCh, _ := connection.CreateChannel(conn)
	connection.DeclareQueue(tempCh, queueName)
	tempCh.Close()

	var wg sync.WaitGroup

	// ❌ CÁCH 1: UNSAFE - Shared Channel (CÓ THỂ BỊ RACE CONDITION)
	fmt.Println("\n❌ CÁCH 1: UNSAFE - Shared Channel")

	unsafeChannel, err := connection.CreateChannel(conn)
	if err != nil {
		log.Fatal(err)
	}
	defer unsafeChannel.Close()

	fmt.Println("⚠️  Chạy 10 goroutines với SHARED CHANNEL...")
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// NGUY HIỂM: Concurrent access vào shared channel
			err := unsafeChannel.Publish("", queueName, false, false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(fmt.Sprintf("Unsafe message from goroutine %d", id)),
					MessageId:   fmt.Sprintf("unsafe-%d", id),
				})

			if err != nil {
				log.Printf("❌ Goroutine %d failed: %v", id, err)
			} else {
				fmt.Printf("📤 Unsafe goroutine %d: SUCCESS\n", id)
			}
		}(i)
	}
	wg.Wait()

	// ✅ CÁCH 2: SAFE - Mỗi Goroutine có Channel riêng
	fmt.Println("\n✅ CÁCH 2: SAFE - Separate Channels")

	fmt.Println("🔒 Chạy 10 goroutines với SEPARATE CHANNELS...")
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// AN TOÀN: Mỗi goroutine tạo channel riêng
			safeChannel, err := connection.CreateChannel(conn)
			if err != nil {
				log.Printf("❌ Goroutine %d không tạo được channel: %v", id, err)
				return
			}
			defer safeChannel.Close()

			err = safeChannel.Publish("", queueName, false, false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(fmt.Sprintf("Safe message from goroutine %d", id)),
					MessageId:   fmt.Sprintf("safe-%d", id),
				})

			if err != nil {
				log.Printf("❌ Safe goroutine %d failed: %v", id, err)
			} else {
				fmt.Printf("📤 Safe goroutine %d: SUCCESS\n", id)
			}
		}(i)
	}
	wg.Wait()

	// ✅ CÁCH 3: SAFE - Shared Channel với Mutex
	fmt.Println("\n✅ CÁCH 3: SAFE - Shared Channel + Mutex")

	mutexChannel, err := connection.CreateChannel(conn)
	if err != nil {
		log.Fatal(err)
	}
	defer mutexChannel.Close()

	var mutex sync.Mutex // Mutex để bảo vệ channel

	fmt.Println("🔐 Chạy 10 goroutines với MUTEX PROTECTION...")
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Lock trước khi publish
			mutex.Lock()
			defer mutex.Unlock()

			err := mutexChannel.Publish("", queueName, false, false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(fmt.Sprintf("Mutex-protected message from goroutine %d", id)),
					MessageId:   fmt.Sprintf("mutex-%d", id),
				})

			if err != nil {
				log.Printf("❌ Mutex goroutine %d failed: %v", id, err)
			} else {
				fmt.Printf("📤 Mutex goroutine %d: SUCCESS\n", id)
			}
		}(i)
	}
	wg.Wait()

	fmt.Println("\n📊 KẾT LUẬN:")
	fmt.Println("   ❌ Shared channel + concurrency = RACE CONDITION")
	fmt.Println("   ✅ Separate channels = THREAD SAFE + PERFORMANCE")
	fmt.Println("   ✅ Shared channel + Mutex = THREAD SAFE nhưng SLOW")
	fmt.Println("   🏆 KHUYẾN NGHỊ: Dùng separate channels!")
}
