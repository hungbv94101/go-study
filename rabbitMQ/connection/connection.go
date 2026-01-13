package connection

import (
	"fmt"
	"log"

	"github.com/streadway/amqp"
)

// GetRabbitMQConnection tạo kết nối đến RabbitMQ server
func GetRabbitMQConnection() (*amqp.Connection, error) {
	// Kết nối đến RabbitMQ server (default: localhost:5672)
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %v", err)
	}

	log.Println("✅ Kết nối RabbitMQ thành công!")
	return conn, nil
}

// CreateChannel tạo channel từ connection
func CreateChannel(conn *amqp.Connection) (*amqp.Channel, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open a channel: %v", err)
	}

	return ch, nil
}

// DeclareQueue khai báo queue
func DeclareQueue(ch *amqp.Channel, queueName string) (amqp.Queue, error) {
	q, err := ch.QueueDeclare(
		queueName, // name
		true,      // durable (persistent)
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)

	if err != nil {
		return amqp.Queue{}, fmt.Errorf("failed to declare queue %s: %v", queueName, err)
	}

	log.Printf("✅ Queue '%s' được tạo thành công!", queueName)
	return q, nil
}
