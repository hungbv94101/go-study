// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func main() {
// 	fmt.Println("🦆 Go Duck Typing Explained")
// 	fmt.Println("============================")

// 	// Demo cách Go nhận diện interface implementation
// 	demoInterfaceImplementation()

// 	// Demo multiple implementations
// 	demoMultipleImplementations()

// 	fmt.Println("\n" + strings.Repeat("=", 50))
// 	fmt.Println("📚 TÓM TẮT: Duck Typing Rules")
// 	fmt.Println(strings.Repeat("=", 50))
// 	fmt.Println("✅ Struct implement interface nếu:")
// 	fmt.Println("   1. Có ĐỦ tất cả methods của interface")
// 	fmt.Println("   2. Method signature CHÍNH XÁC (tên, params, return types)")
// 	fmt.Println("   3. KHÔNG cần khai báo explicit 'implements'")
// 	fmt.Println("")
// 	fmt.Println("❌ Struct KHÔNG implement interface nếu:")
// 	fmt.Println("   1. THIẾU bất kỳ method nào")
// 	fmt.Println("   2. Method có SAI signature (param types, return types)")
// 	fmt.Println("   3. Method có SAI tên")
// 	fmt.Println("")
// 	fmt.Println("🎯 Đây chính là lý do ConcreteVehicleFactory được Go")
// 	fmt.Println("   tự động nhận biết là VehicleFactory implementation!")
// }
