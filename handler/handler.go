package handler

// import (
// 	"bytes"
// 	"embed"
// 	"encoding/json"
// 	"errors"
// 	"fmt"
// 	"io"
// 	"net/http"
// 	"strconv"
// 	"strings"
// 	"sync"
// 	"time"

// 	"go.uber.org/zap"

// 	locationdto "ST/constants/dtos/location"
// 	locationport "ST/interface/handler/location"
// 	trackerport "ST/interface/service/location"
// 	telegramport "ST/interface/service/telegram"
// 	"ST/service"
// )

// type Handler struct {
// 	tracker trackerport.LocationTracker

// 	locationSender telegramport.GroupService
// 	log            *zap.Logger

// 	mu        sync.RWMutex
// 	locations map[string]VehicleLocation
// }

// type VehicleLocation struct {
// 	BusID        string    `json:"bus_id"`
// 	PlateNumber  string    `json:"plate_number"`
// 	VehicleModel string    `json:"vehicle_model"`
// 	DriverName   string    `json:"driver_name"`
// 	RouteName    string    `json:"route_name"`
// 	Lat          float64   `json:"lat"`
// 	Lng          float64   `json:"lng"`
// 	Heading      float64   `json:"heading"`
// 	SpeedKMH     float64   `json:"speed_kmh"`
// 	Status       string    `json:"status"`
// 	LastUpdated  int64     `json:"last_updated"`
// 	UpdatedAt    time.Time `json:"updated_at"`
// }

// type locationAPIResponse struct {
// 	Success bool   `json:"success"`
// 	Message string `json:"message"`
// 	Data    any    `json:"data,omitempty"`
// }

// var _ locationport.LocationPortHandler = (*Handler)(nil)

// // New preserves the original constructor.
// // Telegram dependencies can be supplied with NewWithTelegram.
// func New(t trackerport.LocationTracker, log *zap.Logger) *Handler {
// 	return NewWithTelegram(t, nil, log)
// }

// // NewWithTelegram constructs a handler with Telegram group mapping enabled.
// func NewWithTelegram(
// 	t trackerport.LocationTracker,

// 	sender telegramport.GroupService,
// 	log *zap.Logger,
// ) *Handler {
// 	if log == nil {
// 		log = zap.NewNop()
// 	}

// 	return &Handler{
// 		tracker:        t,
// 		locationSender: sender,
// 		log:            log,
// 		locations:      make(map[string]VehicleLocation),
// 	}
// }

// func (h *Handler) Middleware(next http.Handler) http.Handler {
// 	return h.recoverer(h.accessLog(next))
// }

// //go:embed map.html
// var mapFiles embed.FS

// func (h *Handler) MapPage(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "text/html; charset=utf-8")
// 	http.ServeFileFS(w, r, mapFiles, "map.html")
// }

// // ---- phone / custom device -----------------------------------------------

// func (h *Handler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
// 	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)

// 	body, err := io.ReadAll(r.Body)
// 	if err != nil {
// 		h.fail(w, r, fmt.Errorf("%w: could not read request body: %v",
// 			service.ErrInvalidLocation, err))
// 		return
// 	}

// 	r.Body = io.NopCloser(bytes.NewReader(body))

// 	var in locationdto.UpdateRequest

// 	trimmedBody := bytes.TrimSpace(body)
// 	isJSON := strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") ||
// 		(len(trimmedBody) > 0 && trimmedBody[0] == '{')

// 	if isJSON {
// 		if err := json.Unmarshal(body, &in); err != nil {
// 			h.fail(w, r, fmt.Errorf("%w: bad json: %v",
// 				service.ErrInvalidLocation, err))
// 			return
// 		}
// 	} else {
// 		if err := r.ParseForm(); err != nil {
// 			h.fail(w, r, fmt.Errorf("%w: invalid form data: %v",
// 				service.ErrInvalidLocation, err))
// 			return
// 		}

// 		in.Token = r.PostFormValue("token")
// 		in.ID = r.PostFormValue("id")
// 		in.BusID = r.PostFormValue("bus_id")
// 		in.PlateNumber = r.PostFormValue("plate_number")
// 		in.VehicleModel = r.PostFormValue("vehicle_model")
// 		in.DriverName = r.PostFormValue("driver_name")
// 		in.RouteName = r.PostFormValue("route_name")
// 		in.Status = r.PostFormValue("status")

// 		for _, field := range []struct {
// 			value string
// 			dest  **float64
// 		}{
// 			{r.PostFormValue("lat"), &in.Lat},
// 			{r.PostFormValue("lng"), &in.Lng},
// 			{r.PostFormValue("lon"), &in.Lon},
// 			{r.PostFormValue("heading"), &in.Heading},
// 			{r.PostFormValue("speed_kmh"), &in.SpeedKMH},
// 		} {
// 			parsed, err := parseOptionalFloat(field.value)
// 			if err != nil {
// 				h.fail(w, r, fmt.Errorf("%w: invalid numeric field",
// 					service.ErrInvalidLocation))
// 				return
// 			}
// 			*field.dest = parsed
// 		}

// 		if value := r.PostFormValue("last_updated"); value != "" {
// 			parsed, err := strconv.ParseInt(value, 10, 64)
// 			if err != nil {
// 				h.fail(w, r, fmt.Errorf("%w: invalid last_updated",
// 					service.ErrInvalidLocation))
// 				return
// 			}
// 			in.LastUpdated = &parsed
// 		}
// 	}

// 	if err := in.Validate(); err != nil {
// 		h.fail(w, r, fmt.Errorf("%w: %v", service.ErrInvalidLocation, err))
// 		return
// 	}

// 	token := in.TokenValue()
// 	lng := in.Longitude()

// 	skipped, err := h.tracker.UpdateLocation(
// 		r.Context(),
// 		token,
// 		*in.Lat,
// 		lng,
// 	)
// 	if err != nil {
// 		h.fail(w, r, err)
// 		return
// 	}

// 	// This is the vehicle identifier used by the existing handler.
// 	// For production, ensure it is the canonical vehicle ID associated
// 	// with the authenticated token, not an untrusted client-supplied ID.
// 	busID := in.VehicleID()

// 	h.storeLocation(
// 		busID,
// 		*in.Lat,
// 		lng,
// 		in.Heading,
// 		in.SpeedKMH,
// 		in.Status,
// 		in.PlateNumber,
// 		in.VehicleModel,
// 		in.DriverName,
// 		in.RouteName,
// 		in.LastUpdated,
// 	)

// 	// Telegram delivery is best-effort. A Telegram outage should not
// 	// cause the GPS device to retry a location already accepted by us.
// 	h.sendTelegramLocation(
// 		r,
// 		busID,
// 		*in.Lat,
// 		lng,
// 		in.Heading,
// 		in.SpeedKMH,
// 		in.Status,
// 		in.PlateNumber,
// 		in.DriverName,
// 		in.RouteName,
// 	)

// 	writeJSON(w, http.StatusOK, locationAPIResponse{
// 		Success: true,
// 		Message: "Location received",
// 		Data:    map[string]bool{"skipped": skipped},
// 	})
// }

// func (h *Handler) sendTelegramLocation(
// 	r *http.Request,
// 	busID string,
// 	lat, lng float64,
// 	heading, speed *float64,
// 	status, plate, driver, route string,
// ) {
// 	if h.locationSender == nil || h.locationSender == nil {
// 		return
// 	}

// 	group, err := h.locationSender.GetGroupByVehicleID(r.Context(), busID)
// 	if err != nil {
// 		h.log.Warn("could not find Telegram group for vehicle",
// 			zap.String("vehicle_id", busID),
// 			zap.Error(err))
// 		return
// 	}

// 	if group == nil {
// 		h.log.Debug("vehicle has no Telegram group",
// 			zap.String("vehicle_id", busID))
// 		return
// 	}

// 	message := fmt.Sprintf(
// 		"🚍 Vehicle: %s\nDriver: %s\nRoute: %s\nStatus: %s\nSpeed: %s\nHeading: %s\nLocation: %.6f, %.6f",
// 		valueOrDefault(plate, busID),
// 		valueOrDefault(driver, "Unassigned"),
// 		valueOrDefault(route, "Route unavailable"),
// 		valueOrDefault(status, "moving"),
// 		formatFloatPointer(speed, "N/A"),
// 		formatFloatPointer(heading, "N/A"),
// 		lat,
// 		lng,
// 	)

// 	if err := h.locationSender.SendVehicleLocation(
// 		r.Context(),
// 		string(group.TelegramChatID),
// 		lat,
// 		lng,
// 		message,
// 	); err != nil {
// 		h.log.Warn("failed to send vehicle location to Telegram",
// 			zap.String("vehicle_id", busID),
// 			zap.Int64("telegram_chat_id", group.TelegramChatID),
// 			zap.Error(err))
// 	}
// }

// func valueOrDefault(value, fallback string) string {
// 	if strings.TrimSpace(value) == "" {
// 		return fallback
// 	}
// 	return value
// }

// func formatFloatPointer(value *float64, fallback string) string {
// 	if value == nil {
// 		return fallback
// 	}
// 	return strconv.FormatFloat(*value, 'f', 1, 64)
// }

// func parseOptionalFloat(value string) (*float64, error) {
// 	if value == "" {
// 		return nil, nil
// 	}

// 	parsed, err := strconv.ParseFloat(value, 64)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &parsed, nil
// }

// // ---- latest in-memory location -------------------------------------------

// func (h *Handler) GetLocation(w http.ResponseWriter, r *http.Request) {
// 	busID := r.URL.Query().Get("bus")
// 	if busID == "" {
// 		writeJSON(w, http.StatusBadRequest, locationAPIResponse{
// 			Success: false,
// 			Message: "bus is required",
// 		})
// 		return
// 	}

// 	h.mu.RLock()
// 	location, ok := h.locations[busID]
// 	h.mu.RUnlock()

// 	if !ok {
// 		writeJSON(w, http.StatusNotFound, locationAPIResponse{
// 			Success: false,
// 			Message: "bus not found",
// 		})
// 		return
// 	}

// 	writeJSON(w, http.StatusOK, locationAPIResponse{
// 		Success: true,
// 		Message: "Location fetched successfully",
// 		Data:    location,
// 	})
// }

// func (h *Handler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
// 	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
// }

// func (h *Handler) storeLocation(
// 	busID string,
// 	lat, lng float64,
// 	heading, speed *float64,
// 	status, plate, model, driver, route string,
// 	lastUpdated *int64,
// ) {
// 	h.mu.Lock()
// 	defer h.mu.Unlock()

// 	location, exists := h.locations[busID]
// 	if !exists {
// 		location = VehicleLocation{
// 			BusID:        busID,
// 			PlateNumber:  "N/A",
// 			VehicleModel: "Shuttle",
// 			DriverName:   "Unassigned",
// 			RouteName:    "Route unavailable",
// 		}
// 	}

// 	location.Lat = lat
// 	location.Lng = lng
// 	location.Status = status
// 	if location.Status == "" {
// 		location.Status = "moving"
// 	}

// 	if heading != nil {
// 		location.Heading = *heading
// 	}
// 	if speed != nil {
// 		location.SpeedKMH = *speed
// 	}
// 	if plate != "" {
// 		location.PlateNumber = plate
// 	}
// 	if model != "" {
// 		location.VehicleModel = model
// 	}
// 	if driver != "" {
// 		location.DriverName = driver
// 	}
// 	if route != "" {
// 		location.RouteName = route
// 	}

// 	updatedAt := time.Now().UTC()
// 	location.LastUpdated = updatedAt.Unix()
// 	location.UpdatedAt = updatedAt

// 	if lastUpdated != nil {
// 		location.LastUpdated = *lastUpdated
// 	}

// 	location.BusID = busID
// 	h.locations[busID] = location
// }

// // ---- error mapping --------------------------------------------------------

// func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
// 	switch {
// 	case errors.Is(err, service.ErrUnauthorized):
// 		h.log.Warn("unauthorized request",
// 			zap.String("path", r.URL.Path),
// 			zap.String("remote", r.RemoteAddr))
// 		writeJSON(w, http.StatusUnauthorized, locationAPIResponse{
// 			Success: false,
// 			Message: "unauthorized",
// 		})

// 	case errors.Is(err, service.ErrInvalidLocation):
// 		h.log.Warn("invalid location",
// 			zap.String("path", r.URL.Path),
// 			zap.Error(err))
// 		writeJSON(w, http.StatusBadRequest, locationAPIResponse{
// 			Success: false,
// 			Message: "invalid location",
// 		})

// 	default:
// 		h.log.Error("update failed",
// 			zap.String("path", r.URL.Path),
// 			zap.Error(err))
// 		writeJSON(w, http.StatusBadGateway, locationAPIResponse{
// 			Success: false,
// 			Message: "could not publish location",
// 		})
// 	}
// }

// func writeJSON(w http.ResponseWriter, status int, v any) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	_ = json.NewEncoder(w).Encode(v)
// }

// // ---- middleware -----------------------------------------------------------

// type statusRecorder struct {
// 	http.ResponseWriter
// 	status int
// }

// func (s *statusRecorder) WriteHeader(code int) {
// 	s.status = code
// 	s.ResponseWriter.WriteHeader(code)
// }

// // accessLog logs path only (never the query string: it may contain a token).
// func (h *Handler) accessLog(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		start := time.Now()
// 		rec := &statusRecorder{
// 			ResponseWriter: w,
// 			status:         http.StatusOK,
// 		}

// 		next.ServeHTTP(rec, r)

// 		h.log.Debug("request",
// 			zap.String("method", r.Method),
// 			zap.String("path", r.URL.Path),
// 			zap.Int("status", rec.status),
// 			zap.Duration("took", time.Since(start)),
// 		)
// 	})
// }

// func (h *Handler) recoverer(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		defer func() {
// 			if rec := recover(); rec != nil {
// 				h.log.Error("panic in handler",
// 					zap.Any("panic", rec),
// 					zap.Stack("stack"))
// 				writeJSON(w, http.StatusInternalServerError,
// 					locationAPIResponse{
// 						Success: false,
// 						Message: "internal error",
// 					})
// 			}
// 		}()

// 		next.ServeHTTP(w, r)
// 	})
// }

// // // Package handler is the HTTP layer. It parses input and maps errors to
// // // status codes. GPS inputs end in the same service call:
// // //
// // //	GET  /                phone driver page
// // //	POST /api/location    JSON from the phone page / any custom device
// // //	GET  /map             live vehicle Mini App
// // //	GET  /api/location    latest in-memory vehicle details
// // package handler

// // import (
// // 	"bytes"
// // 	"embed"
// // 	"encoding/json"
// // 	"errors"
// // 	"fmt"
// // 	"io"
// // 	"net/http"
// // 	"strconv"
// // 	"strings"
// // 	"sync"
// // 	"time"

// // 	"go.uber.org/zap"

// // 	locationdto "ST/constants/dtos/location"
// // 	locationport "ST/interface/handler/location"
// // 	trackerport "ST/interface/service/location"
// // 	"ST/service"
// // )

// // type Handler struct {
// // 	tracker   trackerport.LocationTracker
// // 	log       *zap.Logger
// // 	mu        sync.RWMutex
// // 	locations map[string]VehicleLocation
// // }

// // type VehicleLocation struct {
// // 	BusID        string    `json:"bus_id"`
// // 	PlateNumber  string    `json:"plate_number"`
// // 	VehicleModel string    `json:"vehicle_model"`
// // 	DriverName   string    `json:"driver_name"`
// // 	RouteName    string    `json:"route_name"`
// // 	Lat          float64   `json:"lat"`
// // 	Lng          float64   `json:"lng"`
// // 	Heading      float64   `json:"heading"`
// // 	SpeedKMH     float64   `json:"speed_kmh"`
// // 	Status       string    `json:"status"`
// // 	LastUpdated  int64     `json:"last_updated"`
// // 	UpdatedAt    time.Time `json:"updated_at"`
// // }

// // type locationAPIResponse struct {
// // 	Success bool   `json:"success"`
// // 	Message string `json:"message"`
// // 	Data    any    `json:"data,omitempty"`
// // }

// // var _ locationport.LocationPortHandler = (*Handler)(nil)

// // func New(t trackerport.LocationTracker, log *zap.Logger) *Handler {
// // 	return &Handler{
// // 		tracker:   t,
// // 		log:       log,
// // 		locations: make(map[string]VehicleLocation),
// // 	}
// // }

// // func (h *Handler) Middleware(next http.Handler) http.Handler {
// // 	return h.recoverer(h.accessLog(next))
// // }

// // //go:embed map.html
// // var mapFiles embed.FS

// // func (h *Handler) MapPage(w http.ResponseWriter, r *http.Request) {
// // 	w.Header().Set("Content-Type", "text/html; charset=utf-8")
// // 	http.ServeFileFS(w, r, mapFiles, "map.html")
// // }

// // // ---- phone / custom device (JSON) -----------------------------------------
// // func (h *Handler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
// // 	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
// // 	body, err := io.ReadAll(r.Body)
// // 	if err != nil {
// // 		h.fail(w, r, fmt.Errorf("%w: could not read request body: %v", service.ErrInvalidLocation, err))
// // 		return
// // 	}
// // 	r.Body = io.NopCloser(bytes.NewReader(body))

// // 	var in locationdto.UpdateRequest

// // 	trimmedBody := bytes.TrimSpace(body)
// // 	isJSON := strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") ||
// // 		(len(trimmedBody) > 0 && trimmedBody[0] == '{')
// // 	if isJSON {
// // 		if err := json.Unmarshal(body, &in); err != nil {
// // 			h.fail(w, r, fmt.Errorf("%w: bad json: %v", service.ErrInvalidLocation, err))
// // 			return
// // 		}
// // 	} else if err := r.ParseForm(); err != nil {
// // 		h.fail(w, r, fmt.Errorf(
// // 			"%w: invalid form data: %v",
// // 			service.ErrInvalidLocation,
// // 			err,
// // 		))
// // 		return
// // 	} else {
// // 		in.Token = r.PostFormValue("token")
// // 		in.ID = r.PostFormValue("id")
// // 		in.BusID = r.PostFormValue("bus_id")
// // 		in.PlateNumber = r.PostFormValue("plate_number")
// // 		in.VehicleModel = r.PostFormValue("vehicle_model")
// // 		in.DriverName = r.PostFormValue("driver_name")
// // 		in.RouteName = r.PostFormValue("route_name")
// // 		in.Status = r.PostFormValue("status")
// // 		for _, field := range []struct {
// // 			value string
// // 			dest  **float64
// // 		}{
// // 			{r.PostFormValue("lat"), &in.Lat},
// // 			{r.PostFormValue("lng"), &in.Lng},
// // 			{r.PostFormValue("lon"), &in.Lon},
// // 			{r.PostFormValue("heading"), &in.Heading},
// // 			{r.PostFormValue("speed_kmh"), &in.SpeedKMH},
// // 		} {
// // 			parsed, err := parseOptionalFloat(field.value)
// // 			if err != nil {
// // 				h.fail(w, r, fmt.Errorf("%w: invalid numeric field", service.ErrInvalidLocation))
// // 				return
// // 			}
// // 			*field.dest = parsed
// // 		}
// // 		if value := r.PostFormValue("last_updated"); value != "" {
// // 			parsed, err := strconv.ParseInt(value, 10, 64)
// // 			if err != nil {
// // 				h.fail(w, r, fmt.Errorf("%w: invalid last_updated", service.ErrInvalidLocation))
// // 				return
// // 			}
// // 			in.LastUpdated = &parsed
// // 		}
// // 	}

// // 	if err := in.Validate(); err != nil {
// // 		h.fail(w, r, fmt.Errorf("%w: %v", service.ErrInvalidLocation, err))
// // 		return
// // 	}

// // 	token := in.TokenValue()
// // 	lng := in.Longitude()

// // 	skipped, err := h.tracker.UpdateLocation(
// // 		r.Context(),
// // 		token,
// // 		*in.Lat,
// // 		lng,
// // 	)
// // 	if err != nil {
// // 		h.fail(w, r, err)
// // 		return
// // 	}

// // 	busID := in.VehicleID()
// // 	h.storeLocation(busID, *in.Lat, lng, in.Heading, in.SpeedKMH, in.Status,
// // 		in.PlateNumber, in.VehicleModel, in.DriverName, in.RouteName, in.LastUpdated)

// // 	writeJSON(w, http.StatusOK, locationAPIResponse{
// // 		Success: true,
// // 		Message: "Location received",
// // 		Data:    map[string]bool{"skipped": skipped},
// // 	})
// // }

// // func parseOptionalFloat(value string) (*float64, error) {
// // 	if value == "" {
// // 		return nil, nil
// // 	}
// // 	parsed, err := strconv.ParseFloat(value, 64)
// // 	if err != nil {
// // 		return nil, err
// // 	}
// // 	return &parsed, nil
// // }

// // func (h *Handler) GetLocation(w http.ResponseWriter, r *http.Request) {
// // 	busID := r.URL.Query().Get("bus")
// // 	if busID == "" {
// // 		writeJSON(w, http.StatusBadRequest, locationAPIResponse{
// // 			Success: false,
// // 			Message: "bus is required",
// // 		})
// // 		return
// // 	}
// // 	h.mu.RLock()
// // 	location, ok := h.locations[busID]
// // 	h.mu.RUnlock()
// // 	if !ok {
// // 		writeJSON(w, http.StatusNotFound, locationAPIResponse{
// // 			Success: false,
// // 			Message: "bus not found",
// // 		})
// // 		return
// // 	}
// // 	writeJSON(w, http.StatusOK, locationAPIResponse{
// // 		Success: true,
// // 		Message: "Location fetched successfully",
// // 		Data:    location,
// // 	})
// // }

// // func (h *Handler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
// // 	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
// // }

// // func (h *Handler) storeLocation(busID string, lat, lng float64, heading, speed *float64,
// // 	status, plate, model, driver, route string, lastUpdated *int64) {
// // 	h.mu.Lock()
// // 	defer h.mu.Unlock()

// // 	location, exists := h.locations[busID]
// // 	if !exists {
// // 		location = VehicleLocation{
// // 			BusID:        busID,
// // 			PlateNumber:  "N/A",
// // 			VehicleModel: "Shuttle",
// // 			DriverName:   "Unassigned",
// // 			RouteName:    "Route unavailable",
// // 		}
// // 	}
// // 	location.Lat = lat
// // 	location.Lng = lng
// // 	location.Status = status
// // 	if location.Status == "" {
// // 		location.Status = "moving"
// // 	}
// // 	if heading != nil {
// // 		location.Heading = *heading
// // 	}
// // 	if speed != nil {
// // 		location.SpeedKMH = *speed
// // 	}
// // 	if plate != "" {
// // 		location.PlateNumber = plate
// // 	}
// // 	if model != "" {
// // 		location.VehicleModel = model
// // 	}
// // 	if driver != "" {
// // 		location.DriverName = driver
// // 	}
// // 	if route != "" {
// // 		location.RouteName = route
// // 	}
// // 	updatedAt := time.Now().UTC()
// // 	location.LastUpdated = updatedAt.Unix()
// // 	location.UpdatedAt = updatedAt
// // 	if lastUpdated != nil {
// // 		location.LastUpdated = *lastUpdated
// // 	}
// // 	location.BusID = busID
// // 	h.locations[busID] = location
// // }

// // // ---- error mapping ---------------------------------------------------------

// // func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
// // 	switch {
// // 	case errors.Is(err, service.ErrUnauthorized):
// // 		h.log.Warn("unauthorized request", zap.String("path", r.URL.Path), zap.String("remote", r.RemoteAddr))
// // 		writeJSON(w, http.StatusUnauthorized, locationAPIResponse{Success: false, Message: "unauthorized"})
// // 	case errors.Is(err, service.ErrInvalidLocation):
// // 		h.log.Warn("invalid location", zap.String("path", r.URL.Path), zap.Error(err))
// // 		writeJSON(w, http.StatusBadRequest, locationAPIResponse{Success: false, Message: "invalid location"})
// // 	default:
// // 		h.log.Error("update failed", zap.String("path", r.URL.Path), zap.Error(err))
// // 		writeJSON(w, http.StatusBadGateway, locationAPIResponse{Success: false, Message: "could not publish location"})
// // 	}
// // }

// // func writeJSON(w http.ResponseWriter, status int, v any) {
// // 	w.Header().Set("Content-Type", "application/json")
// // 	w.WriteHeader(status)
// // 	_ = json.NewEncoder(w).Encode(v)
// // }

// // // ---- middleware ------------------------------------------------------------

// // type statusRecorder struct {
// // 	http.ResponseWriter
// // 	status int
// // }

// // func (s *statusRecorder) WriteHeader(code int) {
// // 	s.status = code
// // 	s.ResponseWriter.WriteHeader(code)
// // }

// // // accessLog logs path only (never the query string: it contains the token).
// // func (h *Handler) accessLog(next http.Handler) http.Handler {
// // 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// // 		start := time.Now()
// // 		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
// // 		next.ServeHTTP(rec, r)
// // 		h.log.Debug("request",
// // 			zap.String("method", r.Method),
// // 			zap.String("path", r.URL.Path),
// // 			zap.Int("status", rec.status),
// // 			zap.Duration("took", time.Since(start)))
// // 	})
// // }

// // func (h *Handler) recoverer(next http.Handler) http.Handler {
// // 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// // 		defer func() {
// // 			if rec := recover(); rec != nil {
// // 				h.log.Error("panic in handler", zap.Any("panic", rec), zap.Stack("stack"))
// // 				writeJSON(w, http.StatusInternalServerError, locationAPIResponse{Success: false, Message: "internal error"})
// // 			}
// // 		}()
// // 		next.ServeHTTP(w, r)
// // 	})
// // }
