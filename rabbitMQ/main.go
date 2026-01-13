package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Println("🐰 RabbitMQ Demo với Go")
	fmt.Println("=======================")
	fmt.Println()
	fmt.Println("Các demo có sẵn:")
	fmt.Println("1. Basic Producer/Consumer:")
	fmt.Println("   go run producer/main.go")
	fmt.Println("   go run consumer/main.go")
	fmt.Println()
	fmt.Println("2. Work Queue Pattern:")
	fmt.Println("   go run work_queue/worker.go")
	fmt.Println("   go run work_queue/task.go \"Task với nhiều dots...\"")
	fmt.Println()
	fmt.Println("3. Fanout Exchange (Broadcast):")
	fmt.Println("   go run exchange_demo/fanout_subscriber.go subscriber1")
	fmt.Println("   go run exchange_demo/fanout_subscriber.go subscriber2")
	fmt.Println("   go run exchange_demo/fanout_publisher.go")
	fmt.Println()
	fmt.Println("4. Direct Exchange (Routing):")
	fmt.Println("   go run exchange_demo/direct_subscriber.go info warning error")
	fmt.Println("   go run exchange_demo/direct_subscriber.go error")
	fmt.Println("   go run exchange_demo/direct_publisher.go info \"Info message\"")
	fmt.Println("   go run exchange_demo/direct_publisher.go error \"Error message\"")
	fmt.Println()
	fmt.Println("⚠️  Lưu ý: Cần khởi động RabbitMQ server trước:")
	fmt.Println("   brew install rabbitmq")
	fmt.Println("   rabbitmq-server")

	log.Println("📖 Xem README.md để hiểu rõ hơn về cơ chế RabbitMQ")
}
