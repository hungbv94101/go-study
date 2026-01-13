package pipeline

import (
	"fmt"
)

// Stage 1: nhân đôi
func stage1(nums []int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n * 2
		}
		close(out)
	}()
	return out
}

// Stage 2: cộng 1
func stage2(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n + 1
		}
		close(out)
	}()
	return out
}

// Stage 3: in kết quả
func stage3(in <-chan int) {
	for n := range in {
		fmt.Println("Kết quả:", n)
	}
}

func Pipeline() {
	nums := []int{1, 2, 3, 4, 5}

	ch1 := stage1(nums)
	ch2 := stage2(ch1)
	stage3(ch2)
}
