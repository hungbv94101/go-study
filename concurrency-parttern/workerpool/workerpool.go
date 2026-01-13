package workerpool

import (
	"fmt"
	"time"
)

// Worker: đọc job từ channel, xử lý
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("Worker %d xử lý job: %d\n", id, j)
		time.Sleep(500 * time.Millisecond) // giả lập xử lý nặng
		results <- j * j
	}
}

func Workerpool() {
	jobs := make(chan int, 100)
	results := make(chan int, 100)

	// Tạo 3 worker
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// Gửi 5 job
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	// Nhận kết quả
	for a := 1; a <= 5; a++ {
		fmt.Println("Kết quả:", <-results)
	}
}
