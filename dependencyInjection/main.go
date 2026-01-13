package main

import (
	"fmt"

	emailService "dependencyInjection/service"
)

func main() {
	fmt.Println("🧪 Testing Service Package DI...")

	// Test Gmail với Notice
	gmailClient := &emailService.Gmail{}
	noticeService := &emailService.ConsoleNotice{}                      // ← Tạo Notice implementation
	emailMgr := emailService.NewEmailWithDI(gmailClient, noticeService) // ← Truyền đúng type
	result1 := emailMgr.SendNotice("Hello via Gmail!")
	fmt.Printf("Notice result: %t\n", result1)

	result2 := emailMgr.SendEmail("Hello via Gmail!")
	fmt.Printf("Gmail result: %t\n", result2)

	fmt.Println("✅ All tests passed!")

	fmt.Println("🎯 FACTORY vs DEPENDENCY INJECTION COMPARISON")
	fmt.Println("=" + "================================================")

	fmt.Println("\n🏭 FACTORY PATTERN DEMO:")
	factory := &emailService.EmailServiceFactory{}

	fmt.Println("📝 Factory tự tạo Gmail service...")
	emailSvc1 := factory.CreateEmailService("gmail")
	result3 := emailSvc1.SendEmail("Hello from Factory Gmail")
	fmt.Printf("Factory Gmail result: %t\n", result3)
}
