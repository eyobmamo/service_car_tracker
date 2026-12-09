package vichel

/*
   route regeisterd
r.Route("/vehicles", func(r chi.Router) {
	r.Post("/", vehicleHandler.RegisterVehicle)
	r.Get("/", vehicleHandler.ListVehicles)

	r.Get("/{id}", vehicleHandler.GetVehicleByID)
	r.Put("/{id}", vehicleHandler.UpdateVehicle)
	r.Patch("/{id}/status", vehicleHandler.UpdateVehicleStatus)
	r.Delete("/{id}", vehicleHandler.DeleteVehicle)
})
*/
import (
	"encoding/json"
	"net/http"

	dtos "ST/constants/dtos/vehicle"
	"ST/constants/models"
	handler_port "ST/interface/handler/vichel"
	service_port "ST/interface/service/vehicle"
	query "ST/utils/helpers"

	"github.com/go-chi/chi/v5"
)

type VehicleHandler struct {
	vehicleService service_port.VehiclePortService
}

func NewVehicleHandler(
	vehicleService service_port.VehiclePortService,
) handler_port.VehiclePortHandler {
	return &VehicleHandler{
		vehicleService: vehicleService,
	}
}

var _ handler_port.VehiclePortHandler = (*VehicleHandler)(nil)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Total   int64       `json:"total,omitempty"`
}

func writeJSON(
	w http.ResponseWriter,
	statusCode int,
	response APIResponse,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(response)
}

// RegisterVehicle registers a vehicle.
func (h *VehicleHandler) RegisterVehicle(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req dtos.CreateVehicleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	vehicle := &models.Vehicle{
		VehiclePlate: req.VehiclePlate,
		Name:         req.Name,
		Owner:        req.OwnerID,
		GPSDeviceID:  req.GPSDeviceID,
	}

	created, err := h.vehicleService.RegisterVehicle(
		r.Context(),
		vehicle,
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "Vehicle registered successfully",
		Data:    created,
	})
}

// GetVehicleByID retrieves a vehicle by ID.
func (h *VehicleHandler) GetVehicleByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	vehicle, err := h.vehicleService.GetVehicleByID(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Vehicle fetched successfully",
		Data:    vehicle,
	})
}

// ListVehicles retrieves vehicles using query parameters.
func (h *VehicleHandler) ListVehicles(
	w http.ResponseWriter,
	r *http.Request,
) {
	filter := query.BuildFilterStruct(r)

	vehicles, total, err := h.vehicleService.ListVehicles(
		r.Context(),
		filter,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Vehicles fetched successfully",
		Data:    vehicles,
		Total:   total,
	})
}

// UpdateVehicle updates vehicle information.
func (h *VehicleHandler) UpdateVehicle(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	var req dtos.UpdateVehicleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	vehicle := &models.Vehicle{
		VehiclePlate: req.VehiclePlate,
		Name:         req.Name,
		Owner:        req.OwnerID,
		GPSDeviceID:  req.GPSDeviceID,
	}

	updated, err := h.vehicleService.UpdateVehicle(
		r.Context(),
		id,
		vehicle,
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Vehicle updated successfully",
		Data:    updated,
	})
}

// UpdateVehicleStatus enables or disables a vehicle.
func (h *VehicleHandler) UpdateVehicleStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	var req dtos.UpdateVehicleStatusRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	updated, err := h.vehicleService.UpdateVehicleStatus(
		r.Context(),
		id,
		req,
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Vehicle status updated successfully",
		Data:    updated,
	})
}

// DeleteVehicle soft deletes a vehicle.
func (h *VehicleHandler) DeleteVehicle(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	err := h.vehicleService.DeleteVehicle(
		r.Context(),
		id,
	)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Vehicle deleted successfully",
	})
}
