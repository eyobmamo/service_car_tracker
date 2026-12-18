package location

import (
	"errors"
	"math"
	"time"
)

type UpdateRequest struct {
	Token        string   `json:"token"`
	ID           string   `json:"id"`
	BusID        string   `json:"bus_id"`
	PlateNumber  string   `json:"plate_number"`
	VehicleModel string   `json:"vehicle_model"`
	DriverName   string   `json:"driver_name"`
	RouteName    string   `json:"route_name"`
	Lat          *float64 `json:"lat"`
	Lng          *float64 `json:"lng"`
	Lon          *float64 `json:"lon"`
	Heading      *float64 `json:"heading"`
	SpeedKMH     *float64 `json:"speed_kmh"`
	Status       string   `json:"status"`
	LastUpdated  *int64   `json:"last_updated"`
}

func (r UpdateRequest) Validate() error {
	longitude := r.Lng
	if longitude == nil {
		longitude = r.Lon
	}
	if r.Lat == nil || longitude == nil {
		return errors.New("lat and lng are required")
	}
	if !finite(*r.Lat) || *r.Lat < -90 || *r.Lat > 90 {
		return errors.New("latitude out of range")
	}
	if !finite(*longitude) || *longitude < -180 || *longitude > 180 {
		return errors.New("longitude out of range")
	}
	if r.Heading != nil && (!finite(*r.Heading) || *r.Heading < 0 || *r.Heading > 360) {
		return errors.New("heading out of range")
	}
	if r.SpeedKMH != nil && (!finite(*r.SpeedKMH) || *r.SpeedKMH < 0) {
		return errors.New("speed_kmh out of range")
	}
	if r.LastUpdated != nil && *r.LastUpdated <= 0 {
		return errors.New("last_updated must be positive")
	}
	if r.Status != "" && r.Status != "moving" && r.Status != "stopped" && r.Status != "ended" {
		return errors.New("invalid status")
	}
	return nil
}

func (r UpdateRequest) Longitude() float64 {
	if r.Lng != nil {
		return *r.Lng
	}
	return *r.Lon
}

func (r UpdateRequest) TokenValue() string {
	if r.Token != "" {
		return r.Token
	}
	if r.ID != "" {
		return r.ID
	}
	return r.BusID
}

func (r UpdateRequest) VehicleID() string {
	if r.BusID != "" {
		return r.BusID
	}
	if r.ID != "" {
		return r.ID
	}
	return r.TokenValue()
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

type UpdateRequestNew struct {
	Token string  `json:"token"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

type DeviceLocation struct {
	DeviceID  string    `json:"device_id"`
	VehicleID string    `json:"vehicleID"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Heading   *float64  `json:"heading"`
	SpeedKMH  *float64  `json:"speed_kmh"`
	UpdatedAt time.Time `json:"updated_at"`
}
