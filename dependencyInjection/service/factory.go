package emailService

import "fmt"

// =======================================
// FACTORY PATTERN - TỰ TẠO DEPENDENCIES
// =======================================

// EmailServiceFactory - TỰ TẠO tất cả dependencies bên trong
type EmailServiceFactory struct{}

// CreateEmailService - FACTORY TỰ QUYẾT ĐỊNH tạo gì
func (factory *EmailServiceFactory) CreateEmailService(serviceType string) *EmailService {
	fmt.Printf("🏭 FACTORY: Tự tạo EmailService type '%s'...\n", serviceType)

	var emailClient EMail
	var notice Notice

	// ❌ FACTORY TỰ QUYẾT ĐỊNH implementation nào sẽ được tạo
	switch serviceType {
	case "gmail":
		fmt.Println("🏭 FACTORY: Tự tạo Gmail + ConsoleNotice...")
		emailClient = &Gmail{}    // ← TỰ TẠO
		notice = &ConsoleNotice{} // ← TỰ TẠO

	case "outlook":
		fmt.Println("🏭 FACTORY: Tự tạo Outlook + ConsoleNotice...")
		emailClient = &Outlook{}  // ← TỰ TẠO
		notice = &ConsoleNotice{} // ← TỰ TẠO

	default:
		fmt.Println("🏭 FACTORY: Unknown type, tạo Gmail mặc định...")
		emailClient = &Gmail{}    // ← TỰ TẠO
		notice = &ConsoleNotice{} // ← TỰ TẠO
	}

	// Factory TỰ TẠO và trả về EmailService
	return &EmailService{
		emailClient: emailClient,
		notice:      notice,
	}
}

// =======================================
// FACTORY vs DI COMPARISON METHODS
// =======================================

// CreateEmailServiceWithExtraLogic - Factory có thể thêm logic phức tạp
func (factory *EmailServiceFactory) CreateEmailServiceWithExtraLogic(serviceType string) *EmailService {
	fmt.Println("🏭 FACTORY: Creating with business logic...")

	// Factory có thể có BUSINESS LOGIC phức tạp
	if serviceType == "premium" {
		fmt.Println("🏭 FACTORY: Creating PREMIUM service with special config...")
		// Tạo premium service với config đặc biệt
		emailClient := &Gmail{} // Có thể add premium config
		notice := &ConsoleNotice{}

		return &EmailService{
			emailClient: emailClient,
			notice:      notice,
		}
	}

	// Fallback to normal creation
	return factory.CreateEmailService(serviceType)
}

// GetSupportedTypes - Factory biết tất cả types nó có thể tạo
func (factory *EmailServiceFactory) GetSupportedTypes() []string {
	return []string{"gmail", "outlook", "premium"}
}
