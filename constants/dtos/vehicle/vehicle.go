package dtos

type CreateVehicleRequest struct {
	VehiclePlate string `json:"vehicle_plate"`
	Name         string `json:"name"`
	OwnerID      string `json:"owner_id"`
	GPSDeviceID  string `json:"gps_device_id"`
}

type UpdateVehicleRequest struct {
	VehiclePlate string `json:"vehicle_plate"`
	Name         string `json:"name"`
	OwnerID      string `json:"owner_id"`
	GPSDeviceID  string `json:"gps_device_id"`
}

type UpdateVehicleStatusRequest struct {
	IsEnabled bool `json:"is_enabled"`
}
