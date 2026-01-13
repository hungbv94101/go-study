package main

// Bước 3: Factory function đơn giản - tạo xe theo loại

func CreateVehicle(vehicleType string) Vehicle {
	switch vehicleType {
	case "car":
		return &Car{}
	case "bike":
		return &Bike{}
	default:
		return &Car{} // mặc định trả về xe hơi
	}
}
