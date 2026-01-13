package main

import "fmt"

// Bike - xe đạp nâng cao
type Bike struct {
	info       VehicleInfo
	isElectric bool
	isRunning  bool
}

// Constructor cho Bike
func NewBike(config BikeConfig) (*Bike, error) {
	if config.Brand == "" || config.Model == "" {
		return nil, ErrInvalidConfig
	}

	maxSpeed := 25
	if config.IsElectric {
		maxSpeed = 45
	}

	return &Bike{
		info: VehicleInfo{
			Brand:    config.Brand,
			Model:    config.Model,
			Year:     2024,
			MaxSpeed: maxSpeed,
			Color:    config.Color,
		},
		isElectric: config.IsElectric,
		isRunning:  false,
	}, nil
}

func (b *Bike) Drive() string {
	if !b.isRunning {
		return fmt.Sprintf("🚲 %s %s không thể chạy - chưa khởi động!", b.info.Brand, b.info.Model)
	}

	bikeType := "thông thường"
	if b.isElectric {
		bikeType = "điện"
	}

	return fmt.Sprintf("🚲 %s %s (%s) xe đạp %s đang chạy với tốc độ tối đa %d km/h",
		b.info.Brand, b.info.Model, b.info.Color, bikeType, b.info.MaxSpeed)
}

func (b *Bike) GetInfo() VehicleInfo {
	return b.info
}

func (b *Bike) Start() error {
	if b.isRunning {
		return fmt.Errorf("xe đã sẵn sàng")
	}
	b.isRunning = true
	return nil
}

func (b *Bike) Stop() error {
	if !b.isRunning {
		return fmt.Errorf("xe đã dừng")
	}
	b.isRunning = false
	return nil
}

func (b *Bike) GetFuelType() FuelType {
	if b.isElectric {
		return Electric
	}
	return Manual
}
