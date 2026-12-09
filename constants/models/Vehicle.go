package models

import "time"

type Vehicle struct {
	ID           string    `json:"id"`
	VehiclePlate string    `json:"vehicle_plate"`
	Name         string    `json:"name"`
	Owner        string    `json:"owner"`
	GPSDeviceID  string    `json:"gps_device_id"`
	IsEnabled    bool      `json:"is_enabled"`
	IsDeleted    bool      `json:"is_deleted"`
	UpdatedAt    time.Time `json:"updated_at"`
}
