package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	telegramservice "ST/interface/service/telegram"
	helper "ST/utils/helpers"
	"ST/utils/response"
	// "ST/utils/response"
)

type GroupHandler struct {
	service telegramservice.GroupService
}

func NewGroupHandler(
	service telegramservice.GroupService,
) *GroupHandler {
	return &GroupHandler{service: service}
}

type apiResponse struct {
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Total   int64  `json:"total,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
	Error   string `json:"error,omitempty"`
}

type createGroupRequest struct {
	ChatID    int64  `json:"chat_id"`
	GroupName string `json:"group_name"`
}

type updateGroupRequest struct {
	GroupName string `json:"group_name"`
}

type vehicleGroupRequest struct {
	VehicleID string `json:"vehicle_id"`
	GroupID   int64  `json:"group_id"`
	OwnerID   string `json:"owner_id"`
}

func pathInt64(r *http.Request, key string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(r.PathValue(key)), 10, 64)
}

func queryPagination(r *http.Request) (int, int) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	perPage, err := strconv.Atoi(r.URL.Query().Get("per_page"))
	if err != nil || perPage < 1 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}

	return page, perPage
}

func queryStatus(r *http.Request) (*bool, error) {
	value := strings.TrimSpace(r.URL.Query().Get("status"))
	if value == "" {
		return nil, nil
	}

	status, err := strconv.ParseBool(value)
	if err != nil {
		return nil, errors.New("status must be true or false")
	}

	return &status, nil
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data apiResponse,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		writeJSON(w, http.StatusRequestTimeout, apiResponse{
			Error: "request canceled or timed out",
		})
		return
	}

	// Use errors.Is with exported sentinel errors from your
	// service/error package for not-found and conflict errors.
	writeJSON(w, http.StatusInternalServerError, apiResponse{
		Error: err.Error(),
	})
}

func decodeBody(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

// ---------------- GROUP MANAGEMENT ----------------

func (h *GroupHandler) RegisterGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req createGroupRequest

	if err := decodeBody(r, &req); err != nil ||
		req.ChatID == 0 ||
		strings.TrimSpace(req.GroupName) == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "valid chat_id and group_name are required",
		})
		return
	}

	err := h.service.RegisterGroup(
		r.Context(),
		req.ChatID,
		strings.TrimSpace(req.GroupName),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, apiResponse{
		Message: "Telegram group created successfully",
	})
}

func (h *GroupHandler) UpdateGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := pathInt64(r, "groupId")
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "valid group ID is required",
		})
		return
	}

	var req updateGroupRequest
	if err := decodeBody(r, &req); err != nil ||
		strings.TrimSpace(req.GroupName) == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "valid group_name is required",
		})
		return
	}

	if err := h.service.UpdateGroup(
		r.Context(), id, strings.TrimSpace(req.GroupName),
	); err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Telegram group updated successfully",
	})
}

func (h *GroupHandler) GetGroupByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := pathInt64(r, "groupId")
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "valid group ID is required",
		})
		return
	}

	data, err := h.service.GetGroupByID(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Data: data})
}

func (h *GroupHandler) GetAllGroups(
	w http.ResponseWriter,
	r *http.Request,
) {
	filter := helper.BuildFilterStruct(r)
	data, total, err := h.service.ListGroups(
		r.Context(), filter,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	result := map[string]interface{}{
		"items":     data,
		"total":     total,
		"page":      filter.Page,
		"page_size": filter.PerPage,
	}

	response.SendSuccessRespose(
		w,
		response.SuccGroupfetched.Code,
		result,
	)

}

func (h *GroupHandler) DeleteGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := pathInt64(r, "groupId")
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "valid group ID is required",
		})
		return
	}

	if err := h.service.DeleteGroup(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Telegram group deleted successfully",
	})
}

func (h *GroupHandler) EnableGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.changeGroupStatus(w, r, true)
}

func (h *GroupHandler) DisableGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.changeGroupStatus(w, r, false)
}

func (h *GroupHandler) changeGroupStatus(
	w http.ResponseWriter,
	r *http.Request,
	enable bool,
) {
	id, err := pathInt64(r, "groupId")
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "valid group ID is required",
		})
		return
	}

	err = h.service.SetGroupStatus(r.Context(), id, enable)

	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Group status updated successfully",
	})
}

// ---------------- VEHICLE-GROUP MAPPING ----------------

func (h *GroupHandler) LinkVehicleToGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req vehicleGroupRequest
	if err := decodeBody(r, &req); err != nil ||
		strings.TrimSpace(req.VehicleID) == "" ||
		req.GroupID <= 0 ||
		strings.TrimSpace(req.OwnerID) == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "vehicle_id, owner_id and valid group_id are required",
		})
		return
	}

	err := h.service.LinkVehicleToGroup(
		r.Context(),
		strings.TrimSpace(req.VehicleID),
		req.GroupID,
		strings.TrimSpace(req.OwnerID),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, apiResponse{
		Message: "Vehicle linked to Telegram group successfully",
	})
}

func (h *GroupHandler) UpdateVehicleGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req vehicleGroupRequest
	if err := decodeBody(r, &req); err != nil ||
		strings.TrimSpace(req.VehicleID) == "" ||
		req.GroupID <= 0 ||
		strings.TrimSpace(req.OwnerID) == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "vehicle_id, owner_id and valid group_id are required",
		})
		return
	}

	err := h.service.UpdateVehicleGroup(
		r.Context(),
		strings.TrimSpace(req.VehicleID),
		req.GroupID,
		strings.TrimSpace(req.OwnerID),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Vehicle group mapping updated successfully",
	})
}

func (h *GroupHandler) GetVehicleGroup(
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

	data, err := h.service.GetVehicleGroup(r.Context(), vehicleID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Data: data})
}

func (h *GroupHandler) GetAllVehicleGroupMappings(
	w http.ResponseWriter,
	r *http.Request,
) {
	filter := helper.BuildFilterStruct(r)

	data, total, err := h.service.GetAllVehicleGroupMappings(
		r.Context(), filter,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	
	result := map[string]interface{}{
		"items":     data,
		"total":     total,
		"page":      filter.Page,
		"page_size": filter.PerPage,
	}

	response.SendSuccessRespose(
		w,
		response.SuccGroupMappingFetched.Code,
		result,
	)

}

func (h *GroupHandler) GetGroupVehicles(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := pathInt64(r, "groupId")
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "valid group ID is required",
		})
		return
	}

	page, perPage := queryPagination(r)

	data, total, err := h.service.GetGroupVehicles(
		r.Context(), id, page, perPage,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Data: data, Total: total, Page: page, PerPage: perPage,
	})
}

func (h *GroupHandler) UnlinkVehicleFromGroup(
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

	if err := h.service.UnlinkVehicleFromGroup(
		r.Context(), vehicleID,
	); err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Vehicle unlinked from Telegram group",
	})
}

func (h *GroupHandler) EnableVehicleGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.changeVehicleGroupStatus(w, r, true)
}

func (h *GroupHandler) DisableVehicleGroup(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.changeVehicleGroupStatus(w, r, false)
}

func (h *GroupHandler) changeVehicleGroupStatus(
	w http.ResponseWriter,
	r *http.Request,
	enable bool,
) {
	vehicleID := strings.TrimSpace(r.PathValue("vehicleId"))
	if vehicleID == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "vehicle ID is required",
		})
		return
	}

	var err error
	if enable {
		err = h.service.EnableVehicleGroup(r.Context(), vehicleID)
	} else {
		err = h.service.DisableVehicleGroup(r.Context(), vehicleID)
	}

	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Message: "Vehicle-group status updated successfully",
	})
}
