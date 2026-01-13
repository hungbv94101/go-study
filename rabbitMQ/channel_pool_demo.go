package main

import (
	"fmt"
	"log"
	"rabbitmq-demo/connection"
	"sync"

	"github.com/streadway/amqp"
)

// ✅ BEST PRACTICE: Channel Pool Pattern
type ChannelPool struct {
	conn     *amqp.Connection
	channels chan *amqp.Channel
	maxSize  int
	mutex    sync.Mutex
}

func NewChannelPool(conn *amqp.Connection, maxSize int) *ChannelPool {
	pool := &ChannelPool{
		conn:     conn,
		channels: make(chan *amqp.Channel, maxSize),
		maxSize:  maxSize,
	}

	// Pre-create channels
	for i := 0; i < maxSize; i++ {
		ch, err := connection.CreateChannel(conn)
		if err != nil {
			log.Fatal("Failed to create channel for pool:", err)
		}
		pool.channels <- ch
	}

	return pool
}

func (p *ChannelPool) Get() *amqp.Channel {
	return <-p.channels
}

func (p *ChannelPool) Put(ch *amqp.Channel) {
	select {
	case p.channels <- ch:
		// Channel returned to pool
	default:
		// Pool is full, close the channel
		ch.Close()
	}
}

func (p *ChannelPool) Close() {
	close(p.channels)
	for ch := range p.channels {
		ch.Close()
	}
}

func main() {
	fmt.Println("🏆 BEST PRACTICE: Channel Pool Pattern")

	conn, err := connection.GetRabbitMQConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// Tạo channel pool với 5 channels
	pool := NewChannelPool(conn, 5)
	defer pool.Close()

	queueName := "pooled_producer_test"

	var wg sync.WaitGroup

	// 20 goroutines sẽ share 5 channels
	fmt.Println("🔄 20 goroutines share 5 channels...")
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Lấy channel từ pool
			ch := pool.Get()
			defer pool.Put(ch) // Trả về pool khi done

			// Declare queue (idempotent)
			_, err := connection.DeclareQueue(ch, queueName)
			if err != nil {
				log.Printf("❌ Goroutine %d declare queue failed: %v", id, err)
				return
			}

			err = ch.Publish("", queueName, false, false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(fmt.Sprintf("Pooled message from goroutine %d", id)),
					MessageId:   fmt.Sprintf("pool-%d", id),
				})

			if err != nil {
				log.Printf("❌ Pooled goroutine %d failed: %v", id, err)
			} else {
				fmt.Printf("📤 Pooled goroutine %d: SUCCESS (channel reused)\n", id)
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("\n🎯 Channel Pool Benefits:")
	fmt.Println("   ✅ Thread safe")
	fmt.Println("   ✅ Resource efficient")
	fmt.Println("   ✅ High performance")
	fmt.Println("   ✅ Scalable")
}
