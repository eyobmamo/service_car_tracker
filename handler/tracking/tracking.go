package handler

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	locationdto "ST/constants/dtos/location"
	locationport "ST/interface/handler/location"
	locationservice "ST/interface/service/location"
	trackingservice "ST/interface/service/location"
	telegramservice "ST/interface/service/telegram"
	"ST/platform/logger"
	"ST/service"

	"go.uber.org/zap"
)

var mapFiles embed.FS

type Handler struct {
	tracker        locationservice.LocationTracker
	locationSender telegramservice.GroupService
	trackerService trackingservice.LocationTracker
	log            logger.Logger
}

var _ locationport.LocationPortHandler = (*Handler)(nil)

type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func NewTrackingHandler(
	tracker locationservice.LocationTracker,
	locationSender telegramservice.GroupService,
	log logger.Logger,
) *Handler {
	// if log == nil {
	// 	log = logger.NewNop()
	// }

	return &Handler{
		tracker:        tracker,
		locationSender: locationSender,
		log:            log,
	}
}

// UpdateLocation receives, authenticates and saves GPS coordinates.
func (h *Handler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.badRequest(w, "Invalid request body")
		return
	}

	var in locationdto.UpdateRequest

	trimmed := bytes.TrimSpace(body)
	isJSON := strings.Contains(
		strings.ToLower(r.Header.Get("Content-Type")),
		"application/json",
	)

	if !isJSON && len(trimmed) > 0 && trimmed[0] == '{' {
		isJSON = true
	}

	if isJSON {
		if err := json.Unmarshal(body, &in); err != nil {
			h.badRequest(w, "Invalid JSON payload")
			return
		}
	} else {
		values, err := url.ParseQuery(string(body))
		if err != nil {
			h.badRequest(w, "Invalid form payload")
			return
		}

		in.Token = values.Get("token")
		in.ID = values.Get("id")
		in.BusID = values.Get("bus_id")
		in.PlateNumber = values.Get("plate_number")
		in.VehicleModel = values.Get("vehicle_model")
		in.DriverName = values.Get("driver_name")
		in.RouteName = values.Get("route_name")
		in.Status = values.Get("status")

		in.Lat, err = parseOptionalFloat(values.Get("lat"))
		if err != nil {
			h.badRequest(w, "Invalid latitude")
			return
		}

		in.Lng, err = parseOptionalFloat(values.Get("lng"))
		if err != nil {
			h.badRequest(w, "Invalid longitude")
			return
		}

		in.Lon, err = parseOptionalFloat(values.Get("lon"))
		if err != nil {
			h.badRequest(w, "Invalid longitude")
			return
		}

		in.Heading, err = parseOptionalFloat(values.Get("heading"))
		if err != nil {
			h.badRequest(w, "Invalid heading")
			return
		}

		in.SpeedKMH, err = parseOptionalFloat(values.Get("speed_kmh"))
		if err != nil {
			h.badRequest(w, "Invalid speed")
			return
		}

		if updated := values.Get("last_updated"); updated != "" {
			value, parseErr := strconv.ParseInt(updated, 10, 64)
			if parseErr != nil {
				h.badRequest(w, "Invalid last_updated")
				return
			}
			in.LastUpdated = &value
		}
	}

	if err := in.Validate(); err != nil {
		h.badRequest(w, err.Error())
		return
	}

	latitude := *in.Lat
	longitude := in.Longitude()
	token := in.TokenValue()

	skipped, err := h.tracker.UpdateLocation(
		r.Context(),
		token,
		latitude,
		longitude,
	)
	if err != nil {
		h.fail(w, err)
		return
	}

	// This assumes the vehicle ID is supplied by the request.
	// Prefer returning the authenticated vehicle ID from the tracker service.
	vehicleID := in.VehicleID()

	// Telegram errors are logged but do not reject a saved GPS update.
	if !skipped && h.locationSender != nil {
		// message := h.buildLocationMessage(in, latitude, longitude)

		if _, err := h.trackerService.UpdateLocation(
			r.Context(),
			vehicleID,
			latitude,
			longitude,
		); err != nil {
			h.log.Warn(r.Context(),
				"failed to send vehicle location to Telegram",
				zap.String("vehicle_id", vehicleID),
				zap.Error(err),
			)
		}
	}

	h.writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Location updated successfully",
		Data: map[string]any{
			"vehicle_id": vehicleID,
			"latitude":   latitude,
			"longitude":  longitude,
			"skipped":    skipped,
		},
	})
}

// GetLocation retrieves the latest persisted location.
// Example: GET /location?bus=VEHICLE_UUID
func (h *Handler) GetLocation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	vehicleID := strings.TrimSpace(r.URL.Query().Get("bus"))
	if vehicleID == "" {
		h.badRequest(w, "Vehicle ID is required")
		return
	}

	location, err := h.tracker.GetLatestLocation(
		r.Context(),
		vehicleID,
	)
	if err != nil {
		h.fail(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Latest location retrieved successfully",
		Data:    location,
	})
}

// MapPage serves the Telegram Mini App map HTML.
func (h *Handler) MapPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeFileFS(w, r, mapFiles, "map.html")
}

// HealthCheck checks whether the location API is running.
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": "location",
	})
}

func (h *Handler) buildLocationMessage(
	in locationdto.UpdateRequest,
	latitude float64,
	longitude float64,
) string {
	var message strings.Builder

	message.WriteString("🚌 Vehicle Location Update\n")

	if in.PlateNumber != "" {
		fmt.Fprintf(&message, "Plate: %s\n", in.PlateNumber)
	}
	if in.VehicleModel != "" {
		fmt.Fprintf(&message, "Model: %s\n", in.VehicleModel)
	}
	if in.DriverName != "" {
		fmt.Fprintf(&message, "Driver: %s\n", in.DriverName)
	}
	if in.RouteName != "" {
		fmt.Fprintf(&message, "Route: %s\n", in.RouteName)
	}
	if in.Status != "" {
		fmt.Fprintf(&message, "Status: %s\n", in.Status)
	}
	if in.SpeedKMH != nil {
		fmt.Fprintf(&message, "Speed: %.1f km/h\n", *in.SpeedKMH)
	}
	if in.Heading != nil {
		fmt.Fprintf(&message, "Heading: %.1f°\n", *in.Heading)
	}

	fmt.Fprintf(
		&message,
		"Latitude: %.6f\nLongitude: %.6f",
		latitude,
		longitude,
	)

	return message.String()
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError

	switch {
	case errors.Is(err, service.ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, service.ErrInvalidLocation):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrLocationNotFound):
		status = http.StatusNotFound
	}

	h.log.Error(
		context.Background(),
		"location handler error",
		zap.Error(err),
		zap.Int("status", status),
	)

	h.writeJSON(w, status, APIResponse{
		Success: false,
		Message: err.Error(),
	})
}

func (h *Handler) badRequest(w http.ResponseWriter, message string) {
	h.writeJSON(w, http.StatusBadRequest, APIResponse{
		Success: false,
		Message: message,
	})
}

func (h *Handler) writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.log.Error(context.Background(), "failed to encode response", zap.Error(err))
	}
}

func parseOptionalFloat(value string) (*float64, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil, err
	}

	return &number, nil
}
