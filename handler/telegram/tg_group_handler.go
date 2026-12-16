package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	telegramservice "ST/interface/service/telegram"
	"ST/utils/response"
)

type GroupHandler struct {
	service telegramservice.GroupService
}

func NewGroupHandler(
	service telegramservice.GroupService,
) *GroupHandler {
	return &GroupHandler{
		service: service,
	}
}

type registerGroupRequest struct {
	ChatID    int64  `json:"chat_id"`
	GroupName string `json:"group_name"`
}

type sendLocationRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Message   string  `json:"message"`
}

type apiResponse struct {
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// func (h *GroupHandler) RegisterRoutes(mux *http.ServeMux) {
// 	mux.HandleFunc(
// 		"POST /vehicles/{id}/telegram/group",
// 		h.RegisterGroup,
// 	)

// 	mux.HandleFunc(
// 		"GET /vehicles/{id}/telegram/group",
// 		h.GetGroupByVehicleID,
// 	)

// 	mux.HandleFunc(
// 		"DELETE /vehicles/{id}/telegram/group",
// 		h.RemoveGroupByVehicleID,
// 	)

// 	mux.HandleFunc(
// 		"POST /vehicles/{id}/telegram/location",
// 		h.SendVehicleLocation,
// 	)
// }

func (h *GroupHandler) RegisterGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	vehicleID := strings.TrimSpace(r.PathValue("vehicleId"))

	if vehicleID == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "vehicle ID is required",
		})
		return
	}

	var req registerGroupRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "invalid request body",
		})
		return
	}

	err := h.service.RegisterGroup(
		r.Context(),
		vehicleID,
		string(req.ChatID),
		req.GroupName,
	)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, apiResponse{
		Message: "Telegram group registered successfully",
	})
}

func (h *GroupHandler) GetGroupByVehicleID(
	w http.ResponseWriter,
	r *http.Request,
) {
	vehicleID := strings.TrimSpace(r.PathValue("id"))

	group, err := h.service.GetGroupByVehicleID(
		r.Context(),
		vehicleID,
	)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Data: group,
	})
}

func (h *GroupHandler) RemoveGroupByVehicleID(
	w http.ResponseWriter,
	r *http.Request,
) {
	vehicleID := strings.TrimSpace(r.PathValue("id"))

	err := h.service.RemoveGroupByVehicleID(
		r.Context(),
		vehicleID,
	)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Telegram group mapping removed",
	})
}

func (h *GroupHandler) SendVehicleLocation(
	w http.ResponseWriter,
	r *http.Request,
) {
	vehicleID := strings.TrimSpace(r.PathValue("id"))

	var req sendLocationRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "invalid request body",
		})
		return
	}

	err := h.service.SendVehicleLocation(
		r.Context(),
		vehicleID,
		req.Latitude,
		req.Longitude,
		req.Message,
	)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Vehicle location sent",
	})
}

func writeServiceError(
	w http.ResponseWriter,
	err error,
) {
	if errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		writeJSON(w, http.StatusRequestTimeout, apiResponse{
			Error: "request canceled or timed out",
		})
		return
	}

	if errors.Is(err, errors.New(response.ErrGroupNotFound.Message)) {
		writeJSON(w, http.StatusNotFound, apiResponse{
			Error: "Telegram group mapping not found",
		})
		return
	}

	writeJSON(w, http.StatusInternalServerError, apiResponse{
		Error: err.Error(),
	})
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	response apiResponse,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(response)
}
