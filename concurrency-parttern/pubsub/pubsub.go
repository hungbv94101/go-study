package pubsub

import (
	"fmt"
	"sync"
)

// PubSub struct
type PubSub struct {
	subscribers map[string][]chan string
	mutex       sync.Mutex
}

// Tạo PubSub
func NewPubSub() *PubSub {
	return &PubSub{
		subscribers: make(map[string][]chan string),
	}
}

// Subscribe
func (ps *PubSub) Subscribe(topic string) chan string {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	ch := make(chan string)
	ps.subscribers[topic] = append(ps.subscribers[topic], ch)
	return ch
}

// Publish
func (ps *PubSub) Publish(topic string, message string) {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	for _, ch := range ps.subscribers[topic] {
		go func(c chan string) {
			c <- message
		}(ch)
	}
}

func Pubsub() {
	pubsub := NewPubSub()

	// Subscriber 1
	sub1 := pubsub.Subscribe("news")
	go func() {
		for msg := range sub1 {
			fmt.Println("Subscriber 1 received:", msg)
		}
	}()

	// Subscriber 2
	sub2 := pubsub.Subscribe("news")
	go func() {
		for msg := range sub2 {
			fmt.Println("Subscriber 2 received:", msg)
		}
	}()

	// Publisher
	pubsub.Publish("news", "Hello Pub/Sub!")
	pubsub.Publish("news", "Breaking News!")

	select {} // giữ chương trình chạy
}
