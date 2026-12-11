package initiater

// import (
// 	"net/http"
// 	"net/http/httptest"
// 	"testing"
// )

// type routeTestOwnerHandler struct{}

// func (routeTestOwnerHandler) serve(w http.ResponseWriter) {
// 	w.Header().Set("X-Route-Layer", "owner")
// 	w.WriteHeader(http.StatusNoContent)
// }

// func (h routeTestOwnerHandler) CreateOwner(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestOwnerHandler) GetOwnerByID(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestOwnerHandler) ListOwners(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestOwnerHandler) UpdateOwner(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestOwnerHandler) UpdateOwnerStatus(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestOwnerHandler) DeleteOwner(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }

// type routeTestVehicleHandler struct{}

// func (routeTestVehicleHandler) serve(w http.ResponseWriter) {
// 	w.Header().Set("X-Route-Layer", "vehicle")
// 	w.WriteHeader(http.StatusNoContent)
// }

// func (h routeTestVehicleHandler) RegisterVehicle(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestVehicleHandler) GetVehicleByID(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestVehicleHandler) ListVehicles(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestVehicleHandler) UpdateVehicle(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestVehicleHandler) UpdateVehicleStatus(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestVehicleHandler) DeleteVehicle(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }

// type routeTestLocationHandler struct{}

// func (routeTestLocationHandler) serve(w http.ResponseWriter) {
// 	w.Header().Set("X-Route-Layer", "location")
// 	w.WriteHeader(http.StatusNoContent)
// }

// func (h routeTestLocationHandler) DriverPage(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestLocationHandler) UpdateLocation(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestLocationHandler) GetLocation(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestLocationHandler) MapPage(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (h routeTestLocationHandler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
// 	h.serve(w)
// }
// func (routeTestLocationHandler) Middleware(next http.Handler) http.Handler { return next }

// func TestInitRouterRegistersLocationOwnerAndVehicleRoutes(t *testing.T) {
// 	router := InitRouter(HandlerLayer{
// 		Owner:   routeTestOwnerHandler{},
// 		Vehicle: routeTestVehicleHandler{},
// 	}, routeTestLocationHandler{})

// 	tests := []struct {
// 		method string
// 		path   string
// 		layer  string
// 	}{
// 		{http.MethodPost, "/owners", "owner"},
// 		{http.MethodGet, "/owners", "owner"},
// 		{http.MethodGet, "/owners/", "owner"},
// 		{http.MethodGet, "/owners/owner-1", "owner"},
// 		{http.MethodPut, "/owners/owner-1", "owner"},
// 		{http.MethodPatch, "/owners/owner-1/status", "owner"},
// 		{http.MethodDelete, "/owners/owner-1", "owner"},
// 		{http.MethodPost, "/vehicles", "vehicle"},
// 		{http.MethodGet, "/vehicles", "vehicle"},
// 		{http.MethodGet, "/vehicles/", "vehicle"},
// 		{http.MethodGet, "/vehicles/vehicle-1", "vehicle"},
// 		{http.MethodPut, "/vehicles/vehicle-1", "vehicle"},
// 		{http.MethodPatch, "/vehicles/vehicle-1/status", "vehicle"},
// 		{http.MethodDelete, "/vehicles/vehicle-1", "vehicle"},
// 		{http.MethodGet, "/", "location"},
// 		{http.MethodPost, "/api/location", "location"},
// 		{http.MethodGet, "/api/location", "location"},
// 		{http.MethodGet, "/map", "location"},
// 		{http.MethodGet, "/healthz", "location"},
// 	}

// 	for _, test := range tests {
// 		t.Run(test.method+" "+test.path, func(t *testing.T) {
// 			response := httptest.NewRecorder()
// 			router.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
// 			if got := response.Header().Get("X-Route-Layer"); got != test.layer {
// 				t.Fatalf("route layer = %q, want %q (status %d)", got, test.layer, response.Code)
// 			}
// 			wantStatus := http.StatusNoContent
// 			if response.Code != wantStatus {
// 				t.Fatalf("status = %d, want %d", response.Code, wantStatus)
// 			}
// 		})
// 	}
// }
