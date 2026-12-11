package handler

// import (
// 	"context"
// 	"encoding/json"
// 	"net/http"
// 	"net/http/httptest"
// 	"net/url"
// 	"strings"
// 	"testing"

// 	"github.com/go-chi/chi/v5"
// 	"go.uber.org/zap"

// 	"ST/glue/routing"
// )

// type testTracker struct {
// 	token string
// 	lat   float64
// 	lng   float64
// }

// func (t *testTracker) UpdateLocation(_ context.Context, token string, lat, lng float64) (bool, error) {
// 	t.token, t.lat, t.lng = token, lat, lng
// 	return false, nil
// }

// func locationTestServer(h *Handler) http.Handler {
// 	router := chi.NewRouter()
// 	routing.InitLocationRoutes(router, h)
// 	return h.Middleware(router)
// }

// func TestLocationAPIStoresDetailsAndPreservesLegacyJSON(t *testing.T) {
// 	tracker := &testTracker{}
// 	server := locationTestServer(New(tracker, zap.NewNop()))

// 	payload := `{"token":"secret","bus_id":"bus1","plate_number":"AA-2-B4512","vehicle_model":"Toyota Coaster Shuttle","driver_name":"A Driver","route_name":"Bole to CMC Morning Route","lat":9.0054,"lng":38.7636,"heading":270,"speed_kmh":32,"status":"moving"}`
// 	response := httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/location",
// 		strings.NewReader(payload)))
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("POST /api/location status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
// 	}
// 	if tracker.token != "secret" || tracker.lat != 9.0054 || tracker.lng != 38.7636 {
// 		t.Fatalf("tracker received token=%q lat=%v lng=%v", tracker.token, tracker.lat, tracker.lng)
// 	}
// 	var postResult struct {
// 		Success bool            `json:"success"`
// 		Data    map[string]bool `json:"data"`
// 	}
// 	if err := json.Unmarshal(response.Body.Bytes(), &postResult); err != nil {
// 		t.Fatal(err)
// 	}
// 	if !postResult.Success {
// 		t.Fatalf("POST response did not use the success envelope: %s", response.Body)
// 	}

// 	response = httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/location?bus=bus1", nil))
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("GET /api/location status = %d, want %d", response.Code, http.StatusOK)
// 	}
// 	var result struct {
// 		Success bool            `json:"success"`
// 		Data    VehicleLocation `json:"data"`
// 	}
// 	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
// 		t.Fatal(err)
// 	}
// 	got := result.Data
// 	if !result.Success {
// 		t.Fatalf("location response marked unsuccessful: %s", response.Body)
// 	}
// 	if got.BusID != "bus1" || got.PlateNumber != "AA-2-B4512" ||
// 		got.VehicleModel != "Toyota Coaster Shuttle" || got.DriverName != "A Driver" ||
// 		got.RouteName != "Bole to CMC Morning Route" || got.Lat != 9.0054 ||
// 		got.Lng != 38.7636 || got.Heading != 270 || got.SpeedKMH != 32 ||
// 		got.Status != "moving" || got.LastUpdated <= 0 || got.UpdatedAt.IsZero() {
// 		t.Fatalf("unexpected stored location: %+v", got)
// 	}

// 	reducedPayload := `{"token":"secret","bus_id":"bus1","lat":9.006,"lng":38.764}`
// 	response = httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/location",
// 		strings.NewReader(reducedPayload)))
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("reduced GPS POST status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
// 	}
// 	response = httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/location?bus=bus1", nil))
// 	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
// 		t.Fatal(err)
// 	}
// 	got = result.Data
// 	if got.PlateNumber != "AA-2-B4512" || got.VehicleModel != "Toyota Coaster Shuttle" ||
// 		got.Lat != 9.006 || got.Lng != 38.764 || got.Heading != 270 || got.SpeedKMH != 32 {
// 		t.Fatalf("optional details were not preserved: %+v", got)
// 	}

// 	legacyJSON := `{"token":"secret","lat":9.01,"lon":38.77}`
// 	response = httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/location",
// 		strings.NewReader(legacyJSON)))
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("legacy JSON POST status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
// 	}
// 	response = httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/location?bus=secret", nil))
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("legacy bus lookup status = %d, want %d", response.Code, http.StatusOK)
// 	}
// 	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
// 		t.Fatal(err)
// 	}
// 	got = result.Data
// 	if got.Lng != 38.77 || got.PlateNumber != "N/A" || got.Status != "moving" {
// 		t.Fatalf("unexpected legacy location defaults: %+v", got)
// 	}
// }

// func TestLocationAPIAcceptsLegacyFormAndMapRoute(t *testing.T) {
// 	server := locationTestServer(New(&testTracker{}, zap.NewNop()))
// 	form := url.Values{"id": {"secret"}, "lat": {"9.01"}, "lon": {"38.77"}}
// 	request := httptest.NewRequest(http.MethodPost, "/api/location", strings.NewReader(form.Encode()))
// 	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
// 	response := httptest.NewRecorder()
// 	server.ServeHTTP(response, request)
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("form POST status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
// 	}

// 	response = httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/map", nil))
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("GET /map status = %d, want %d", response.Code, http.StatusOK)
// 	}
// 	if !strings.Contains(response.Body.String(), "Telegram.WebApp") ||
// 		!strings.Contains(response.Body.String(), "tile.openstreetmap.org") {
// 		t.Fatal("GET /map did not serve the Mini App")
// 	}

// 	response = httptest.NewRecorder()
// 	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/osmand?id=secret&lat=9.01&lon=38.77", nil))
// 	if response.Code != http.StatusNotFound {
// 		t.Fatalf("GET /osmand status = %d, want %d", response.Code, http.StatusNotFound)
// 	}
// }
