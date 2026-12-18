package location

import "net/http"

type LocationPortHandler interface {
	// DriverPage(w http.ResponseWriter, r *http.Request)
	UpdateLocation(w http.ResponseWriter, r *http.Request)
	GetLocation(w http.ResponseWriter, r *http.Request)
	MapPage(w http.ResponseWriter, r *http.Request)
	HealthCheck(w http.ResponseWriter, r *http.Request)
}

// type LocationPortHandler interface {
//     UpdateLocation(w http.ResponseWriter, r *http.Request)
//     GetLocation(w http.ResponseWriter, r *http.Request)
// }
