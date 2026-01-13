// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func main() {
// 	fmt.Println("🚀 Advanced Factory Pattern Demo")
// 	fmt.Println("=====================================")

// 	// 1. Tạo Registry để quản lý các factory
// 	registry := NewVehicleRegistry()

// 	// 2. Đăng ký các factory
// 	toyotaFactory := NewVehicleFactory("Toyota")
// 	bmwFactory := NewVehicleFactory("BMW")

// 	registry.RegisterFactory("toyota", toyotaFactory)
// 	registry.RegisterFactory("bmw", bmwFactory)
// 	registry.ListFactories()

// 	fmt.Println("\n" + strings.Repeat("=", 50))
// 	fmt.Println("🎯 Demo 1: Sử dụng Factory trực tiếp")
// 	fmt.Println(strings.Repeat("=", 50))

// 	// 3. Sử dụng factory để tạo xe với config chi tiết
// 	factory, _ := registry.GetFactory("toyota")

// 	// Tạo xe hơi
// 	carConfig := CarConfig{
// 		Brand:    "Toyota",
// 		Model:    "Camry",
// 		Year:     2024,
// 		Color:    "silver",
// 		FuelType: Hybrid,
// 	}

// 	car, err := factory.CreateCar(carConfig)
// 	if err != nil {
// 		fmt.Printf("❌ Lỗi tạo xe: %v\n", err)
// 	} else {
// 		demonstrateVehicle(car, "Toyota Camry")
// 	}

// 	fmt.Println("\n" + strings.Repeat("=", 50))
// 	fmt.Println("🎯 Demo 2: Sử dụng Builder Pattern")
// 	fmt.Println(strings.Repeat("=", 50))

// 	// 4. Sử dụng Builder pattern
// 	bmwFactory2, _ := registry.GetFactory("bmw")
// 	builder := NewVehicleBuilder(bmwFactory2)
// 	director := NewVehicleDirector(builder)

// 	// Tạo xe sang trọng
// 	luxuryCar, err := director.BuildLuxuryCar()
// 	if err != nil {
// 		fmt.Printf("❌ Lỗi tạo xe sang: %v\n", err)
// 	} else {
// 		demonstrateVehicle(luxuryCar, "BMW X7 Luxury")
// 	}

// 	// Tạo xe đạp điện
// 	eBike, err := director.BuildElectricBike()
// 	if err != nil {
// 		fmt.Printf("❌ Lỗi tạo xe đạp điện: %v\n", err)
// 	} else {
// 		demonstrateVehicle(eBike, "VinFast Klara")
// 	}

// 	fmt.Println("\n" + strings.Repeat("=", 50))
// 	fmt.Println("🎯 Demo 3: Custom Builder")
// 	fmt.Println(strings.Repeat("=", 50))

// 	// 5. Tự build xe theo ý muốn
// 	customCar, err := builder.
// 		SetType("car").
// 		SetBrand("BMW").
// 		SetModel("i8").
// 		SetYear(2024).
// 		SetColor("blue").
// 		SetFuelType(Electric).
// 		Build()

// 	if err != nil {
// 		fmt.Printf("❌ Lỗi tạo xe custom: %v\n", err)
// 	} else {
// 		demonstrateVehicle(customCar, "BMW i8 Custom")
// 	}

// 	fmt.Println("\n" + strings.Repeat("=", 50))
// 	fmt.Println("🎯 Demo 4: Error Handling")
// 	fmt.Println(strings.Repeat("=", 50))

// 	// 6. Demo error handling
// 	invalidConfig := CarConfig{
// 		Brand: "", // lỗi: brand trống
// 		Model: "Test",
// 		Year:  1800, // lỗi: năm không hợp lệ
// 	}

// 	_, err = factory.CreateCar(invalidConfig)
// 	if err != nil {
// 		fmt.Printf("✅ Error handling hoạt động: %v\n", err)
// 	}
// }

// // demonstrateVehicle - demo đầy đủ tính năng của xe
// func demonstrateVehicle(vehicle Vehicle, name string) {
// 	fmt.Printf("\n🚗 Demonstrating: %s\n", name)
// 	fmt.Printf("📋 Info: %+v\n", vehicle.GetInfo())
// 	fmt.Printf("⛽ Fuel Type: %s\n", vehicle.GetFuelType())

// 	// Thử chạy trước khi khởi động
// 	fmt.Printf("🔄 Before start: %s\n", vehicle.Drive())

// 	// Khởi động
// 	if err := vehicle.Start(); err != nil {
// 		fmt.Printf("❌ Start error: %v\n", err)
// 	} else {
// 		fmt.Printf("✅ Started successfully\n")
// 	}

// 	// Chạy sau khi khởi động
// 	fmt.Printf("🏃 After start: %s\n", vehicle.Drive())

// 	// Dừng
// 	if err := vehicle.Stop(); err != nil {
// 		fmt.Printf("❌ Stop error: %v\n", err)
// 	} else {
// 		fmt.Printf("🛑 Stopped successfully\n")
// 	}
// }
