// Package handler is the HTTP layer. It only parses input and maps errors to
// status codes. Three ways in, all end in the same service call:
//
//	GET  /                phone driver page
//	POST /api/location    JSON from the phone page / any custom device
//	GET|POST /osmand      Traccar Client, OsmAnd, Traccar "forward.url" (id, lat, lon)
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.uber.org/zap"

	"ST/service"
)

type Tracker interface {
	UpdateLocation(ctx context.Context, token string, lat, lon float64) (skipped bool, err error)
}

type Handler struct {
	tracker Tracker
	log     *zap.Logger
}

func New(t Tracker, log *zap.Logger) *Handler {
	return &Handler{tracker: t, log: log}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.page)
	mux.HandleFunc("POST /api/location", h.apiLocation)
	mux.HandleFunc("GET /osmand", h.osmand)
	mux.HandleFunc("POST /osmand", h.osmand)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	return h.recoverer(h.accessLog(mux))
}

// ---- phone / custom device (JSON) -----------------------------------------

func (h *Handler) apiLocation(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)

	var in struct {
		Token string   `json:"token"`
		Lat   *float64 `json:"lat"`
		Lon   *float64 `json:"lon"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.fail(w, r, fmt.Errorf("%w: bad json: %v", service.ErrInvalidLocation, err))
		return
	}
	if in.Lat == nil || in.Lon == nil {
		h.fail(w, r, fmt.Errorf("%w: lat and lon are required", service.ErrInvalidLocation))
		return
	}

	skipped, err := h.tracker.UpdateLocation(r.Context(), in.Token, *in.Lat, *in.Lon)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "skipped": skipped})
}

// ---- GPS apps / trackers (OsmAnd-style: ?id=TOKEN&lat=..&lon=..) -----------

func (h *Handler) osmand(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil { // reads query string and form body
		h.fail(w, r, fmt.Errorf("%w: %v", service.ErrInvalidLocation, err))
		return
	}
	lat, err1 := strconv.ParseFloat(r.FormValue("lat"), 64)
	lon, err2 := strconv.ParseFloat(r.FormValue("lon"), 64)
	if err1 != nil || err2 != nil {
		h.fail(w, r, fmt.Errorf("%w: lat/lon missing or not numbers", service.ErrInvalidLocation))
		return
	}

	if _, err := h.tracker.UpdateLocation(r.Context(), r.FormValue("id"), lat, lon); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

// ---- error mapping ---------------------------------------------------------

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrUnauthorized):
		h.log.Warn("unauthorized request", zap.String("path", r.URL.Path), zap.String("remote", r.RemoteAddr))
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "unauthorized"})
	case errors.Is(err, service.ErrInvalidLocation):
		h.log.Warn("invalid location", zap.String("path", r.URL.Path), zap.Error(err))
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid location"})
	default:
		h.log.Error("update failed", zap.String("path", r.URL.Path), zap.Error(err))
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": "could not publish location"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ---- middleware ------------------------------------------------------------

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// accessLog logs path only (never the query string: it contains the token).
func (h *Handler) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		h.log.Debug("request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", rec.status),
			zap.Duration("took", time.Since(start)))
	})
}

func (h *Handler) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				h.log.Error("panic in handler", zap.Any("panic", rec), zap.Stack("stack"))
				writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "internal error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
