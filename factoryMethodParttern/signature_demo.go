package main

import "fmt"

func demonstrateCompileError() {
	fmt.Println("\n🔬 DEMO: Chứng minh lỗi compile")
	fmt.Println("=====================================")

	// ✅ ConcreteVehicleFactory - ĐÚNG signature
	fmt.Println("✅ ConcreteVehicleFactory:")
	correctFactory := NewVehicleFactory("Correct")

	// Có thể assign cho VehicleFactory interface
	var factory1 VehicleFactory = correctFactory
	fmt.Printf("  %T assigned to VehicleFactory ✓\n", correctFactory)
	_ = factory1

	// ✅ CorrectButDifferentFactory - cũng ĐÚNG signature
	fmt.Println("\n✅ CorrectButDifferentFactory:")
	anotherFactory := &CorrectButDifferentFactory{location: "Vietnam", workers: 50}

	// Cũng có thể assign cho VehicleFactory interface
	var factory2 VehicleFactory = anotherFactory
	fmt.Printf("  %T assigned to VehicleFactory ✓\n", anotherFactory)
	_ = factory2

	fmt.Println("\n❌ WrongSignatureFactory:")
	wrongFactory := &WrongSignatureFactory{name: "Wrong"}
	fmt.Printf("  %T được tạo thành công\n", wrongFactory)

	// NHƯNG KHÔNG THỂ assign cho VehicleFactory interface!
	fmt.Println("  Thử assign cho VehicleFactory interface...")
	fmt.Println("  var factory3 VehicleFactory = wrongFactory  // ← LỖI COMPILE!")
	fmt.Println("  Lý do: CreateCar() signature không match!")

	// Nếu uncomment dòng này sẽ có lỗi compile:
	// var factory3 VehicleFactory = wrongFactory

	fmt.Println("\n🔍 SO SÁNH SIGNATURE:")
	fmt.Println("  Interface cần: CreateCar(CarConfig) (Vehicle, error)")
	fmt.Println("  WrongFactory có: CreateCar(CarConfig) Vehicle")
	fmt.Println("  → THIẾU error return type!")

	testMethodSignatures()
}

func testMethodSignatures() {
	fmt.Println("\n🧪 TEST: Method signature chi tiết")
	fmt.Println("=====================================")

	// Test với reflection để show signature
	wrongFactory := &WrongSignatureFactory{name: "Test"}

	// Test các method của wrongFactory
	fmt.Println("🔍 WrongSignatureFactory methods:")

	config := CarConfig{Brand: "Test", Model: "Test", Year: 2024, Color: "red", FuelType: Gasoline}

	// Gọi method CreateCar - chú ý return type
	fmt.Println("  Calling CreateCar()...")
	vehicle := wrongFactory.CreateCar(config) // Chỉ trả về Vehicle, KHÔNG có error
	fmt.Printf("    Result: %T (chỉ 1 return value)\n", vehicle)

	bikeConfig := BikeConfig{Brand: "Test", Model: "Test", Color: "blue", IsElectric: false}

	// Gọi method CreateBike
	fmt.Println("  Calling CreateBike()...")
	bike, err := wrongFactory.CreateBike(bikeConfig) // Trả về Vehicle và error
	fmt.Printf("    Result: %T, %T (2 return values)\n", bike, err)

	// Gọi GetSupportedTypes
	fmt.Println("  Calling GetSupportedTypes()...")
	types := wrongFactory.GetSupportedTypes()
	fmt.Printf("    Result: %T\n", types)

	fmt.Println("\n📋 TÓM TẮT:")
	fmt.Println("  CreateCar() returns: Vehicle (thiếu error)")
	fmt.Println("  CreateBike() returns: (Vehicle, error) ✓")
	fmt.Println("  GetSupportedTypes() returns: []string ✓")
	fmt.Println("")
	fmt.Println("  → Chỉ cần 1 method sai signature là KHÔNG match interface!")
}
