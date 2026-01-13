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
	fmt.Println("📡 PUB/SUB PATTERN: Go Channels vs RabbitMQ")
	fmt.Println("=" * 50)

	// =============================================================
	// PHẦN 1: GO CHANNELS - Fan-out Pub/Sub
	// =============================================================
	fmt.Println("\n🏠 GO CHANNELS - Fan-out Pattern")
	goPubSub()

	// =============================================================
	// PHẦN 2: RABBITMQ - Fanout Exchange Pub/Sub
	// =============================================================
	fmt.Println("\n🌐 RABBITMQ - Fanout Exchange")
	rabbitMQPubSub()

	// =============================================================
	// PHẦN 3: RABBITMQ - Topic-based Pub/Sub
	// =============================================================
	fmt.Println("\n🎯 RABBITMQ - Topic Exchange (Advanced)")
	rabbitMQTopicPubSub()
}

// =============================================================
// GO CHANNELS PUB/SUB
// =============================================================
func goPubSub() {
	type Message struct {
		Topic   string
		Content string
	}

	// Publisher channel
	pubChan := make(chan Message, 10)

	// Subscriber channels
	subscriber1 := make(chan Message, 10)
	subscriber2 := make(chan Message, 10)
	subscriber3 := make(chan Message, 10)

	var wg sync.WaitGroup

	// FAN-OUT GOROUTINE - Distribute messages to all subscribers
	go func() {
		for msg := range pubChan {
			// Broadcast to all subscribers
			subscriber1 <- msg
			subscriber2 <- msg
			subscriber3 <- msg
			fmt.Printf("📡 [Fan-out] Distributed: %s\n", msg.Content)
		}
		close(subscriber1)
		close(subscriber2)
		close(subscriber3)
	}()

	// SUBSCRIBERS
	wg.Add(3)

	// Subscriber 1 - Logger
	go func() {
		defer wg.Done()
		for msg := range subscriber1 {
			fmt.Printf("📝 [Logger] Received: %s (topic: %s)\n", msg.Content, msg.Topic)
			time.Sleep(50 * time.Millisecond)
		}
	}()

	// Subscriber 2 - Emailer
	go func() {
		defer wg.Done()
		for msg := range subscriber2 {
			fmt.Printf("📧 [Emailer] Received: %s (topic: %s)\n", msg.Content, msg.Topic)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Subscriber 3 - SMS
	go func() {
		defer wg.Done()
		for msg := range subscriber3 {
			fmt.Printf("📱 [SMS] Received: %s (topic: %s)\n", msg.Content, msg.Topic)
			time.Sleep(150 * time.Millisecond)
		}
	}()

	// PUBLISHER
	go func() {
		defer close(pubChan)

		messages := []Message{
			{"user.signup", "User John registered"},
			{"user.login", "User John logged in"},
			{"order.created", "Order #123 created"},
			{"payment.success", "Payment #456 processed"},
		}

		for _, msg := range messages {
			pubChan <- msg
			fmt.Printf("📤 [Publisher] Published: %s\n", msg.Content)
			time.Sleep(200 * time.Millisecond)
		}
	}()

	wg.Wait()
	fmt.Println("✅ Go Channels Pub/Sub completed!")
}

// =============================================================
// RABBITMQ FANOUT PUB/SUB
// =============================================================
func rabbitMQPubSub() {
	conn, err := connection.GetRabbitMQConnection()
	if err != nil {
		log.Printf("❌ Cannot connect to RabbitMQ: %v", err)
		fmt.Println("⚠️  Run 'rabbitmq-server' to test RabbitMQ pub/sub!")
		return
	}
	defer conn.Close()

	exchangeName := "events_fanout"
	var wg sync.WaitGroup

	// PUBLISHER
	wg.Add(1)
	go func() {
		defer wg.Done()

		ch, err := connection.CreateChannel(conn)
		if err != nil {
			log.Printf("❌ Publisher channel error: %v", err)
			return
		}
		defer ch.Close()

		// Declare Fanout Exchange
		err = ch.ExchangeDeclare(
			exchangeName, // name
			"fanout",     // type - FANOUT broadcasts to ALL queues
			true,         // durable
			false,        // auto-deleted
			false,        // internal
			false,        // no-wait
			nil,          // arguments
		)
		if err != nil {
			log.Printf("❌ Exchange declare error: %v", err)
			return
		}

		events := []string{
			"🎉 User registered successfully",
			"🔐 User logged in",
			"🛒 New order created",
			"💳 Payment completed",
			"📦 Order shipped",
		}

		for i, event := range events {
			err = ch.Publish(
				exchangeName, // exchange - FANOUT
				"",           // routing key (ignored for fanout)
				false,        // mandatory
				false,        // immediate
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(event),
					MessageId:   fmt.Sprintf("event-%d", i+1),
				})

			if err != nil {
				log.Printf("❌ Publish error: %v", err)
			} else {
				fmt.Printf("📡 [RabbitMQ Publisher] Published: %s\n", event)
			}
			time.Sleep(300 * time.Millisecond)
		}
	}()

	// SUBSCRIBERS - Each gets ALL messages
	subscribers := []string{"Logger", "Emailer", "Analytics"}

	for _, subscriberName := range subscribers {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()

			ch, err := connection.CreateChannel(conn)
			if err != nil {
				log.Printf("❌ %s channel error: %v", name, err)
				return
			}
			defer ch.Close()

			// Declare exchange (idempotent)
			ch.ExchangeDeclare(exchangeName, "fanout", true, false, false, false, nil)

			// Create exclusive queue for this subscriber
			q, err := ch.QueueDeclare(
				"",    // name (auto-generated)
				false, // durable
				false, // delete when unused
				true,  // exclusive - unique to this connection
				false, // no-wait
				nil,   // arguments
			)
			if err != nil {
				log.Printf("❌ %s queue error: %v", name, err)
				return
			}

			// Bind queue to exchange
			err = ch.QueueBind(
				q.Name,       // queue name
				"",           // routing key (ignored for fanout)
				exchangeName, // exchange
				false,
				nil,
			)
			if err != nil {
				log.Printf("❌ %s bind error: %v", name, err)
				return
			}

			// Consume messages
			msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
			if err != nil {
				log.Printf("❌ %s consume error: %v", name, err)
				return
			}

			fmt.Printf("📥 [%s] Subscriber ready...\n", name)

			timeout := time.After(5 * time.Second)
			for {
				select {
				case d, ok := <-msgs:
					if !ok {
						return
					}
					fmt.Printf("📨 [%s] Received: %s\n", name, d.Body)

				case <-timeout:
					fmt.Printf("⏰ [%s] Timeout\n", name)
					return
				}
			}
		}(subscriberName)
	}

	wg.Wait()
	fmt.Println("✅ RabbitMQ Fanout Pub/Sub completed!")
}

// =============================================================
// RABBITMQ TOPIC PUB/SUB (Advanced)
// =============================================================
func rabbitMQTopicPubSub() {
	conn, err := connection.GetRabbitMQConnection()
	if err != nil {
		fmt.Println("⚠️  Skipping Topic Pub/Sub - No RabbitMQ connection")
		return
	}
	defer conn.Close()

	exchangeName := "events_topic"
	var wg sync.WaitGroup

	// PUBLISHER - publishes to different topics
	wg.Add(1)
	go func() {
		defer wg.Done()

		ch, err := connection.CreateChannel(conn)
		if err != nil {
			log.Printf("❌ Topic publisher error: %v", err)
			return
		}
		defer ch.Close()

		// Declare Topic Exchange
		err = ch.ExchangeDeclare(exchangeName, "topic", true, false, false, false, nil)
		if err != nil {
			log.Printf("❌ Topic exchange error: %v", err)
			return
		}

		events := []struct {
			routingKey string
			message    string
		}{
			{"user.signup", "New user registered"},
			{"user.login", "User logged in"},
			{"order.created", "Order was created"},
			{"order.shipped", "Order was shipped"},
			{"payment.success", "Payment successful"},
			{"payment.failed", "Payment failed"},
		}

		for _, event := range events {
			err = ch.Publish(exchangeName, event.routingKey, false, false,
				amqp.Publishing{
					ContentType: "text/plain",
					Body:        []byte(event.message),
				})

			if err != nil {
				log.Printf("❌ Topic publish error: %v", err)
			} else {
				fmt.Printf("🎯 [Topic Publisher] %s: %s\n", event.routingKey, event.message)
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()

	// TOPIC SUBSCRIBERS with different patterns
	topicSubscribers := []struct {
		name    string
		pattern string
	}{
		{"User Service", "user.*"},      // All user events
		{"Order Service", "order.*"},    // All order events
		{"Payment Logger", "payment.*"}, // All payment events
		{"All Events", "#"},             // ALL events
	}

	for _, sub := range topicSubscribers {
		wg.Add(1)
		go func(subscriberName, routingPattern string) {
			defer wg.Done()

			ch, err := connection.CreateChannel(conn)
			if err != nil {
				log.Printf("❌ %s topic channel error: %v", subscriberName, err)
				return
			}
			defer ch.Close()

			ch.ExchangeDeclare(exchangeName, "topic", true, false, false, false, nil)

			q, err := ch.QueueDeclare("", false, false, true, false, nil)
			if err != nil {
				log.Printf("❌ %s topic queue error: %v", subscriberName, err)
				return
			}

			err = ch.QueueBind(q.Name, routingPattern, exchangeName, false, nil)
			if err != nil {
				log.Printf("❌ %s topic bind error: %v", subscriberName, err)
				return
			}

			msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
			if err != nil {
				log.Printf("❌ %s topic consume error: %v", subscriberName, err)
				return
			}

			fmt.Printf("🎯 [%s] Listening for pattern: %s\n", subscriberName, routingPattern)

			timeout := time.After(4 * time.Second)
			for {
				select {
				case d, ok := <-msgs:
					if !ok {
						return
					}
					fmt.Printf("📨 [%s] Received (%s): %s\n", subscriberName, d.RoutingKey, d.Body)

				case <-timeout:
					fmt.Printf("⏰ [%s] Topic timeout\n", subscriberName)
					return
				}
			}
		}(sub.name, sub.pattern)
	}

	wg.Wait()
	fmt.Println("✅ RabbitMQ Topic Pub/Sub completed!")

	fmt.Println("\n🎯 PUB/SUB SUMMARY:")
	fmt.Println("   🏠 Go Channels: Fast, in-process, manual fan-out")
	fmt.Println("   📡 RabbitMQ Fanout: Distributed, automatic broadcast")
	fmt.Println("   🎯 RabbitMQ Topic: Pattern matching, flexible routing")
}
