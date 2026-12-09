package vehicle

import "net/http"

type VehiclePortHandler interface {
	RegisterVehicle(w http.ResponseWriter, r *http.Request)
	GetVehicleByID(w http.ResponseWriter, r *http.Request)
	ListVehicles(w http.ResponseWriter, r *http.Request)
	UpdateVehicle(w http.ResponseWriter, r *http.Request)
	UpdateVehicleStatus(w http.ResponseWriter, r *http.Request)
	DeleteVehicle(w http.ResponseWriter, r *http.Request)
}
