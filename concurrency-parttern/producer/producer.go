package producer

import (
	"fmt"
	"time"
)

func producer(ch chan<- int) {
	for i := 1; i <= 5; i++ {
		fmt.Println("Producer tạo job:", i)
		ch <- i
		time.Sleep(200 * time.Millisecond)
	}
	close(ch) // báo là không còn job nữa
}

func consumer(ch <-chan int) {
	for job := range ch {
		fmt.Println("Consumer xử lý job:", job)
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println("Consumer: hết job rồi")
}

func ProducerConsumer() {
	ch := make(chan int)

	go producer(ch)
	consumer(ch)
}
