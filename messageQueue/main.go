package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// Message struct
type Message struct {
	ID      string    `json:"id"`
	Topic   string    `json:"topic"`
	Payload string    `json:"payload"`
	SentAt  time.Time `json:"sent_at"`
}

// MessageQueue struct
type MessageQueue struct {
	queues map[string]chan Message
	mutex  sync.RWMutex
}

// NewMessageQueue tạo message queue mới
func NewMessageQueue() *MessageQueue {
	return &MessageQueue{
		queues: make(map[string]chan Message),
	}
}

// CreateTopic tạo topic mới
func (mq *MessageQueue) CreateTopic(topic string, bufferSize int) {
	mq.mutex.Lock()
	defer mq.mutex.Unlock()

	if _, exists := mq.queues[topic]; !exists {
		mq.queues[topic] = make(chan Message, bufferSize)
		fmt.Printf("✅ Topic '%s' created with buffer size %d\n", topic, bufferSize)
	}
}

// Publish gửi message vào topic
func (mq *MessageQueue) Publish(topic string, payload string) error {
	mq.mutex.RLock()
	queue, exists := mq.queues[topic]
	mq.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("topic '%s' does not exist", topic)
	}

	message := Message{
		ID:      fmt.Sprintf("msg-%d", time.Now().UnixNano()),
		Topic:   topic,
		Payload: payload,
		SentAt:  time.Now(),
	}

	select {
	case queue <- message:
		fmt.Printf("📨 Message published to topic '%s': %s\n", topic, payload)
		return nil
	default:
		return fmt.Errorf("topic '%s' is full", topic)
	}
}

// Subscribe đăng ký nhận message từ topic
func (mq *MessageQueue) Subscribe(topic string, consumerID string) (<-chan Message, error) {
	mq.mutex.RLock()
	queue, exists := mq.queues[topic]
	mq.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("topic '%s' does not exist", topic)
	}

	fmt.Printf("🔔 Consumer '%s' subscribed to topic '%s'\n", consumerID, topic)
	return queue, nil
}

// GetTopics trả về danh sách topics
func (mq *MessageQueue) GetTopics() []string {
	mq.mutex.RLock()
	defer mq.mutex.RUnlock()

	topics := make([]string, 0, len(mq.queues))
	for topic := range mq.queues {
		topics = append(topics, topic)
	}
	return topics
}

// Producer function
func producer(mq *MessageQueue, topic string, messages []string, delay time.Duration) {
	for i, msg := range messages {
		err := mq.Publish(topic, fmt.Sprintf("%s #%d", msg, i+1))
		if err != nil {
			log.Printf("❌ Producer error: %v", err)
		}
		time.Sleep(delay)
	}
}

// Consumer function
func consumer(mq *MessageQueue, topic string, consumerID string, wg *sync.WaitGroup) {
	defer wg.Done()

	msgChan, err := mq.Subscribe(topic, consumerID)
	if err != nil {
		log.Printf("❌ Consumer %s error: %v", consumerID, err)
		return
	}

	for {
		select {
		case msg, ok := <-msgChan:
			if !ok {
				fmt.Printf("🔚 Consumer %s: channel closed\n", consumerID)
				return
			}
			fmt.Printf("📦 Consumer %s received: [%s] %s (ID: %s)\n",
				consumerID, msg.Topic, msg.Payload, msg.ID)

			// Simulate processing time
			time.Sleep(time.Millisecond * 100)

		case <-time.After(5 * time.Second):
			fmt.Printf("⏰ Consumer %s: timeout, stopping\n", consumerID)
			return
		}
	}
}

func main() {
	fmt.Println("🚀 Message Queue Demo Starting...")

	// Tạo message queue
	mq := NewMessageQueue()

	// Tạo topics
	mq.CreateTopic("orders", 10)
	mq.CreateTopic("notifications", 5)
	mq.CreateTopic("analytics", 3)

	// Hiển thị topics
	fmt.Printf("📋 Available topics: %v\n\n", mq.GetTopics())

	var wg sync.WaitGroup

	// Khởi động consumers
	wg.Add(4)
	go consumer(mq, "orders", "OrderProcessor-1", &wg)
	go consumer(mq, "orders", "OrderProcessor-2", &wg)
	go consumer(mq, "notifications", "NotificationService", &wg)
	go consumer(mq, "analytics", "AnalyticsEngine", &wg)

	// Chờ 1 giây để consumers sẵn sàng
	time.Sleep(time.Second)

	// Khởi động producers
	go producer(mq, "orders", []string{
		"Order for iPhone 15",
		"Order for MacBook Pro",
		"Order for AirPods",
		"Order for iPad",
	}, 500*time.Millisecond)

	go producer(mq, "notifications", []string{
		"Welcome email",
		"Order confirmation",
		"Shipping notification",
	}, 700*time.Millisecond)

	go producer(mq, "analytics", []string{
		"User login event",
		"Purchase event",
		"Page view event",
	}, 1*time.Second)

	// Chờ consumers hoàn thành
	wg.Wait()

	fmt.Println("\n🏁 Message Queue Demo Completed!")
}
