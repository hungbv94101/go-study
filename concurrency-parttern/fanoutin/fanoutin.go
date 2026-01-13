package fanoutin

import (
	"fmt"
	"sync"
)

// Worker: nhận số → trả về bình phương
func worker(id int, input <-chan int, output chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for n := range input {
		fmt.Printf("Worker %d xử lý %d\n", id, n)
		output <- n * n
	}
}

func FanoutIn() {
	input := make(chan int)
	output := make(chan int)

	var wg sync.WaitGroup

	// FAN-OUT: tạo 3 worker
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, input, output, &wg)
	}

	// Producer: gửi dữ liệu vào input channel
	go func() {
		nums := []int{1, 2, 3, 4, 5, 6}
		for _, n := range nums {
			input <- n
		}
		close(input) // báo worker dừng
	}()

	// Gom kết quả bằng fan-in
	go func() {
		wg.Wait()
		close(output)
	}()

	// Consumer: đọc kết quả từ output channel
	for result := range output {
		fmt.Println("Kết quả:", result)
	}
}
