// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func main() {
// 	fmt.Println("🔍 Method Signature Analysis")
// 	fmt.Println("============================")

// 	// Demo tại sao WrongSignatureFactory không work
// 	demonstrateCompileError()

// 	fmt.Println("\n" + strings.Repeat("=", 60))
// 	fmt.Println("🎯 GIẢI THÍCH CHI TIẾT")
// 	fmt.Println(strings.Repeat("=", 60))

// 	fmt.Println("VehicleFactory interface yêu cầu CHÍNH XÁC:")
// 	fmt.Println("  CreateCar(CarConfig) (Vehicle, error)  ← 2 return values")
// 	fmt.Println("  CreateBike(BikeConfig) (Vehicle, error)")
// 	fmt.Println("  GetSupportedTypes() []string")
// 	fmt.Println("")

// 	fmt.Println("WrongSignatureFactory có:")
// 	fmt.Println("  CreateCar(CarConfig) Vehicle           ← chỉ 1 return value!")
// 	fmt.Println("  CreateBike(BikeConfig) (Vehicle, error) ✓")
// 	fmt.Println("  GetSupportedTypes() []string           ✓")
// 	fmt.Println("")

// 	fmt.Println("❌ Kết quả: KHÔNG match interface vì CreateCar() thiếu error return")
// 	fmt.Println("✅ Go yêu cầu method signature phải HOÀN TOÀN giống nhau!")
// }
