package main

import "fmt"

func main() {
	fmt.Println("🏭 Factory Pattern - Bài học cơ bản")
	fmt.Println("=====================================")

	// Bước 4: Sử dụng factory để tạo xe

	// Tạo xe hơi
	car := CreateVehicle("car")
	fmt.Println(car.Drive())

	// Tạo xe đạp
	bike := CreateVehicle("bike")
	fmt.Println(bike.Drive())

	// Thử tạo loại xe không tồn tại
	unknown := CreateVehicle("airplane")
	fmt.Println(unknown.Drive())
}
