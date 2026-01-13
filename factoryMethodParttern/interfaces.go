package main

import "errors"

// Bước 1: Interfaces nâng cao

// Vehicle - interface cơ bản
type Vehicle interface {
	Drive() string
	GetInfo() VehicleInfo
	Start() error
	Stop() error
	GetFuelType() FuelType
}

// VehicleInfo - thông tin chi tiết xe
type VehicleInfo struct {
	Brand    string
	Model    string
	Year     int
	MaxSpeed int
	Color    string
}

// FuelType - loại nhiên liệu
type FuelType string

const (
	Gasoline FuelType = "gasoline"
	Electric FuelType = "electric"
	Hybrid   FuelType = "hybrid"
	Manual   FuelType = "manual" // xe đạp
)

// VehicleFactory - Abstract factory interface
type VehicleFactory interface {
	CreateCar(config CarConfig) (Vehicle, error)
	CreateBike(config BikeConfig) (Vehicle, error)
	GetSupportedTypes() []string
}

// Config structs cho từng loại xe
type CarConfig struct {
	Brand    string
	Model    string
	Year     int
	Color    string
	FuelType FuelType
}

type BikeConfig struct {
	Brand      string
	Model      string
	Color      string
	IsElectric bool
}

// Custom errors
var (
	ErrInvalidVehicleType = errors.New("invalid vehicle type")
	ErrInvalidConfig      = errors.New("invalid configuration")
	ErrEngineNotStarted   = errors.New("engine not started")
)
