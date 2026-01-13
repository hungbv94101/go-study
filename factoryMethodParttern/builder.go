package main

import "fmt"

// VehicleBuilder - Builder pattern để tạo xe với nhiều tùy chọn
type VehicleBuilder struct {
	vehicleType string
	brand       string
	model       string
	year        int
	color       string
	fuelType    FuelType
	isElectric  bool
	factory     VehicleFactory
}

// NewVehicleBuilder - tạo builder mới
func NewVehicleBuilder(factory VehicleFactory) *VehicleBuilder {
	return &VehicleBuilder{
		factory: factory,
		year:    2024,
		color:   "white",
	}
}

// SetType - set loại xe
func (b *VehicleBuilder) SetType(vehicleType string) *VehicleBuilder {
	b.vehicleType = vehicleType
	return b
}

// SetBrand - set hãng xe
func (b *VehicleBuilder) SetBrand(brand string) *VehicleBuilder {
	b.brand = brand
	return b
}

// SetModel - set model xe
func (b *VehicleBuilder) SetModel(model string) *VehicleBuilder {
	b.model = model
	return b
}

// SetYear - set năm sản xuất
func (b *VehicleBuilder) SetYear(year int) *VehicleBuilder {
	b.year = year
	return b
}

// SetColor - set màu xe
func (b *VehicleBuilder) SetColor(color string) *VehicleBuilder {
	b.color = color
	return b
}

// SetFuelType - set loại nhiên liệu (cho xe hơi)
func (b *VehicleBuilder) SetFuelType(fuelType FuelType) *VehicleBuilder {
	b.fuelType = fuelType
	return b
}

// SetElectric - set xe đạp điện
func (b *VehicleBuilder) SetElectric(isElectric bool) *VehicleBuilder {
	b.isElectric = isElectric
	return b
}

// Build - xây dựng vehicle
func (b *VehicleBuilder) Build() (Vehicle, error) {
	switch b.vehicleType {
	case "car":
		if b.fuelType == "" {
			b.fuelType = Gasoline // default
		}

		config := CarConfig{
			Brand:    b.brand,
			Model:    b.model,
			Year:     b.year,
			Color:    b.color,
			FuelType: b.fuelType,
		}
		return b.factory.CreateCar(config)

	case "bike":
		config := BikeConfig{
			Brand:      b.brand,
			Model:      b.model,
			Color:      b.color,
			IsElectric: b.isElectric,
		}
		return b.factory.CreateBike(config)

	default:
		return nil, fmt.Errorf("loại xe không hỗ trợ: %s", b.vehicleType)
	}
}

// VehicleDirector - Director pattern để có sẵn một số config phổ biến
type VehicleDirector struct {
	builder *VehicleBuilder
}

// NewVehicleDirector - tạo director mới
func NewVehicleDirector(builder *VehicleBuilder) *VehicleDirector {
	return &VehicleDirector{builder: builder}
}

// BuildLuxuryCar - tạo xe hơi sang trọng
func (d *VehicleDirector) BuildLuxuryCar() (Vehicle, error) {
	return d.builder.
		SetType("car").
		SetBrand("BMW").
		SetModel("X7").
		SetYear(2024).
		SetColor("black").
		SetFuelType(Hybrid).
		Build()
}

// BuildEconomyCar - tạo xe hơi tiết kiệm
func (d *VehicleDirector) BuildEconomyCar() (Vehicle, error) {
	return d.builder.
		SetType("car").
		SetBrand("Toyota").
		SetModel("Vios").
		SetYear(2024).
		SetColor("white").
		SetFuelType(Gasoline).
		Build()
}

// BuildElectricBike - tạo xe đạp điện
func (d *VehicleDirector) BuildElectricBike() (Vehicle, error) {
	return d.builder.
		SetType("bike").
		SetBrand("VinFast").
		SetModel("Klara").
		SetColor("red").
		SetElectric(true).
		Build()
}

// BuildMountainBike - tạo xe đạp địa hình
func (d *VehicleDirector) BuildMountainBike() (Vehicle, error) {
	return d.builder.
		SetType("bike").
		SetBrand("Giant").
		SetModel("ATX").
		SetColor("green").
		SetElectric(false).
		Build()
}
