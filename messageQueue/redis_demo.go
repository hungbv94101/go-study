package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisMessageQueue struct
type RedisMessageQueue struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisMessageQueue tạo Redis message queue
func NewRedisMessageQueue() *RedisMessageQueue {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis server address
		Password: "",               // No password
		DB:       0,                // Default DB
	})

	ctx := context.Background()

	// Test connection
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ Cannot connect to Redis: %v", err)
	}

	fmt.Println("✅ Connected to Redis successfully")

	return &RedisMessageQueue{
		client: rdb,
		ctx:    ctx,
	}
}

// Publish gửi message vào channel
func (rmq *RedisMessageQueue) Publish(channel string, message string) error {
	err := rmq.client.Publish(rmq.ctx, channel, message).Err()
	if err != nil {
		return err
	}

	fmt.Printf("📨 Published to channel '%s': %s\n", channel, message)
	return nil
}

// Subscribe đăng ký nhận message từ channel
func (rmq *RedisMessageQueue) Subscribe(channels []string, consumerID string, wg *sync.WaitGroup) {
	defer wg.Done()

	pubsub := rmq.client.Subscribe(rmq.ctx, channels...)
	defer pubsub.Close()

	fmt.Printf("🔔 Consumer '%s' subscribed to channels: %v\n", consumerID, channels)

	ch := pubsub.Channel()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				fmt.Printf("🔚 Consumer %s: channel closed\n", consumerID)
				return
			}

			fmt.Printf("📦 Consumer %s received from '%s': %s\n",
				consumerID, msg.Channel, msg.Payload)

			// Simulate processing time
			time.Sleep(100 * time.Millisecond)

		case <-time.After(10 * time.Second):
			fmt.Printf("⏰ Consumer %s: timeout, stopping\n", consumerID)
			return
		}
	}
}

// Publisher function
func redisPublisher(rmq *RedisMessageQueue, channel string, messages []string, delay time.Duration) {
	for i, msg := range messages {
		fullMsg := fmt.Sprintf("%s #%d - %s", msg, i+1, time.Now().Format("15:04:05"))
		err := rmq.Publish(channel, fullMsg)
		if err != nil {
			log.Printf("❌ Publisher error: %v", err)
		}
		time.Sleep(delay)
	}
}

func main() {
	fmt.Println("🚀 Redis Message Queue Demo Starting...")

	// Kiểm tra Redis connection trước
	fmt.Println("🔍 Checking Redis connection...")

	// Tạo Redis message queue
	rmq := NewRedisMessageQueue()

	var wg sync.WaitGroup

	// Khởi động subscribers
	wg.Add(3)
	go rmq.Subscribe([]string{"orders"}, "OrderProcessor", &wg)
	go rmq.Subscribe([]string{"notifications", "emails"}, "NotificationService", &wg)
	go rmq.Subscribe([]string{"analytics", "orders"}, "AnalyticsEngine", &wg)

	// Chờ 2 giây để subscribers sẵn sàng
	time.Sleep(2 * time.Second)

	// Khởi động publishers
	go redisPublisher(rmq, "orders", []string{
		"New iPhone order",
		"MacBook Pro order",
		"AirPods order",
	}, 1*time.Second)

	go redisPublisher(rmq, "notifications", []string{
		"Welcome email sent",
		"Order confirmed",
		"Shipping update",
	}, 1500*time.Millisecond)

	go redisPublisher(rmq, "analytics", []string{
		"User login tracked",
		"Purchase tracked",
		"Page view tracked",
	}, 2*time.Second)

	// Chờ subscribers hoàn thành
	wg.Wait()

	fmt.Println("\n🏁 Redis Message Queue Demo Completed!")
}
