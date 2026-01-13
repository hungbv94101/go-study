package main

import "fmt"

// Demo Duck Typing trong Go
func demoInterfaceImplementation() {
	fmt.Println("\n🦆 DEMO: Duck Typing trong Go")
	fmt.Println("=====================================")

	// VehicleFactory interface yêu cầu 3 methods:
	fmt.Println("📋 VehicleFactory interface yêu cầu:")
	fmt.Println("  1. CreateCar(config CarConfig) (Vehicle, error)")
	fmt.Println("  2. CreateBike(config BikeConfig) (Vehicle, error)")
	fmt.Println("  3. GetSupportedTypes() []string")

	// ConcreteVehicleFactory có đủ 3 methods này
	factory := NewVehicleFactory("Demo")

	// Go tự động hiểu factory là VehicleFactory
	fmt.Println("\n✅ ConcreteVehicleFactory CÓ ĐỦ các methods:")
	checkImplementation(factory)

	// Demo struct THIẾU method
	fmt.Println("\n❌ Demo struct THIẾU method:")
	_ = &IncompleteFactory{name: "Incomplete"}
	// incompleteFactory KHÔNG thể dùng làm VehicleFactory
	// checkImplementation(incompleteFactory) // ← Lỗi compile!
	fmt.Println("  IncompleteFactory thiếu method CreateBike() → KHÔNG phải VehicleFactory")

	// Demo struct có SAI signature
	fmt.Println("\n❌ Demo struct có SAI method signature:")
	_ = &WrongSignatureFactory{name: "Wrong"}
	// wrongFactory KHÔNG thể dùng làm VehicleFactory
	// checkImplementation(wrongFactory) // ← Lỗi compile!
	fmt.Println("  WrongSignatureFactory có CreateCar() nhưng sai signature → KHÔNG phải VehicleFactory")

	fmt.Println("\n🎯 KẾT LUẬN:")
	fmt.Println("  Go sử dụng 'duck typing': Nếu nó đi như vịt, kêu như vịt → đó là vịt!")
	fmt.Println("  Chỉ cần struct có ĐỦ methods với ĐÚNG signature → tự động là implementation")
}

// Hàm này nhận VehicleFactory interface
func checkImplementation(factory VehicleFactory) {
	fmt.Printf("  ✅ %T được Go nhận diện là VehicleFactory\n", factory)
	fmt.Printf("  📝 Supported types: %v\n", factory.GetSupportedTypes())
}

// IncompleteFactory - THIẾU method CreateBike
type IncompleteFactory struct {
	name string
}

func (f *IncompleteFactory) CreateCar(config CarConfig) (Vehicle, error) {
	return nil, nil
}

func (f *IncompleteFactory) GetSupportedTypes() []string {
	return []string{"car"}
}

// THIẾU: CreateBike method → KHÔNG phải VehicleFactory

// WrongSignatureFactory - có method nhưng SAI signature
type WrongSignatureFactory struct {
	name string
}

// SAI signature: thiếu error return
func (f *WrongSignatureFactory) CreateCar(config CarConfig) Vehicle {
	return nil
}

func (f *WrongSignatureFactory) CreateBike(config BikeConfig) (Vehicle, error) {
	return nil, nil
}

func (f *WrongSignatureFactory) GetSupportedTypes() []string {
	return []string{"car", "bike"}
}

// CorrectButDifferentFactory - struct khác nhưng CÓ ĐỦ methods
type CorrectButDifferentFactory struct {
	location string
	workers  int
}

func (f *CorrectButDifferentFactory) CreateCar(config CarConfig) (Vehicle, error) {
	fmt.Printf("🏗️  [%s Factory với %d workers] Tạo xe hơi\n", f.location, f.workers)
	return NewCar(config)
}

func (f *CorrectButDifferentFactory) CreateBike(config BikeConfig) (Vehicle, error) {
	fmt.Printf("🏗️  [%s Factory với %d workers] Tạo xe đạp\n", f.location, f.workers)
	return NewBike(config)
}

func (f *CorrectButDifferentFactory) GetSupportedTypes() []string {
	return []string{"car", "bike", "truck"} // khác data nhưng vẫn OK
}

// Demo multiple implementations
func demoMultipleImplementations() {
	fmt.Println("\n🔄 DEMO: Multiple Implementations")
	fmt.Println("=====================================")

	// 2 struct khác nhau nhưng cùng implement VehicleFactory
	factory1 := NewVehicleFactory("Toyota")
	factory2 := &CorrectButDifferentFactory{location: "Vietnam", workers: 100}

	// Cả 2 đều có thể dùng làm VehicleFactory
	factories := []VehicleFactory{factory1, factory2}

	for i, factory := range factories {
		fmt.Printf("\n Factory %d: %T\n", i+1, factory)
		fmt.Printf("  Supported: %v\n", factory.GetSupportedTypes())
	}

	fmt.Println("\n🎯 NHẬN XÉT:")
	fmt.Println("  - Các struct hoàn toàn khác nhau có thể cùng implement 1 interface")
	fmt.Println("  - Go không quan tâm struct tên gì, chỉ cần có đúng methods")
	fmt.Println("  - Đây chính là sức mạnh của duck typing!")
}
