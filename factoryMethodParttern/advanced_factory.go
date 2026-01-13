package main

import "fmt"

// ConcreteVehicleFactory - implementation của VehicleFactory
type ConcreteVehicleFactory struct {
	name string
}

// NewVehicleFactory - tạo factory mới
func NewVehicleFactory(name string) *ConcreteVehicleFactory {
	return &ConcreteVehicleFactory{name: name}
}

func (f *ConcreteVehicleFactory) CreateCar(config CarConfig) (Vehicle, error) {
	fmt.Printf("🏭 [%s Factory] Đang sản xuất xe hơi...\n", f.name)

	// Validation
	if config.Year < 1900 || config.Year > 2030 {
		return nil, fmt.Errorf("năm sản xuất không hợp lệ: %d", config.Year)
	}

	car, err := NewCar(config)
	if err != nil {
		return nil, fmt.Errorf("lỗi tạo xe hơi: %w", err)
	}

	fmt.Printf("✅ Hoàn thành sản xuất %s %s\n", config.Brand, config.Model)
	return car, nil
}

func (f *ConcreteVehicleFactory) CreateBike(config BikeConfig) (Vehicle, error) {
	fmt.Printf("🏭 [%s Factory] Đang sản xuất xe đạp...\n", f.name)

	bike, err := NewBike(config)
	if err != nil {
		return nil, fmt.Errorf("lỗi tạo xe đạp: %w", err)
	}

	bikeType := "thông thường"
	if config.IsElectric {
		bikeType = "điện"
	}

	fmt.Printf("✅ Hoàn thành sản xuất xe đạp %s %s %s\n", bikeType, config.Brand, config.Model)
	return bike, nil
}

func (f *ConcreteVehicleFactory) GetSupportedTypes() []string {
	return []string{"car", "bike"}
}

// VehicleRegistry - Registry pattern để quản lý các factory
type VehicleRegistry struct {
	factories map[string]VehicleFactory
}

// NewVehicleRegistry - tạo registry mới
func NewVehicleRegistry() *VehicleRegistry {
	return &VehicleRegistry{
		factories: make(map[string]VehicleFactory),
	}
}

// RegisterFactory - đăng ký factory
func (r *VehicleRegistry) RegisterFactory(name string, factory VehicleFactory) {
	r.factories[name] = factory
	fmt.Printf("📝 Đã đăng ký factory: %s\n", name)
}

// GetFactory - lấy factory theo tên
func (r *VehicleRegistry) GetFactory(name string) (VehicleFactory, error) {
	factory, exists := r.factories[name]
	if !exists {
		return nil, fmt.Errorf("factory '%s' không tồn tại", name)
	}
	return factory, nil
}

// GetAllFactories - lấy danh sách tất cả factory
func (r *VehicleRegistry) GetAllFactories() map[string]VehicleFactory {
	return r.factories
}

// ListFactories - in ra danh sách factory
func (r *VehicleRegistry) ListFactories() {
	fmt.Println("📋 Danh sách Factory đã đăng ký:")
	for name, factory := range r.factories {
		fmt.Printf("  - %s: hỗ trợ %v\n", name, factory.GetSupportedTypes())
	}
}
