package main

import "fmt"

// Car - xe hơi nâng cao
type Car struct {
	info      VehicleInfo
	fuelType  FuelType
	isRunning bool
}

// Constructor cho Car
func NewCar(config CarConfig) (*Car, error) {
	if config.Brand == "" || config.Model == "" {
		return nil, ErrInvalidConfig
	}

	return &Car{
		info: VehicleInfo{
			Brand:    config.Brand,
			Model:    config.Model,
			Year:     config.Year,
			MaxSpeed: 200,
			Color:    config.Color,
		},
		fuelType:  config.FuelType,
		isRunning: false,
	}, nil
}

func (c *Car) Drive() string {
	if !c.isRunning {
		return fmt.Sprintf("🚗 %s %s không thể chạy - chưa khởi động!", c.info.Brand, c.info.Model)
	}
	return fmt.Sprintf("🚗 %s %s (%s) đang chạy với nhiên liệu %s",
		c.info.Brand, c.info.Model, c.info.Color, c.fuelType)
}

func (c *Car) GetInfo() VehicleInfo {
	return c.info
}

func (c *Car) Start() error {
	if c.isRunning {
		return fmt.Errorf("xe đã được khởi động")
	}
	c.isRunning = true
	return nil
}

func (c *Car) Stop() error {
	if !c.isRunning {
		return fmt.Errorf("xe đã tắt máy")
	}
	c.isRunning = false
	return nil
}

func (c *Car) GetFuelType() FuelType {
	return c.fuelType
}
