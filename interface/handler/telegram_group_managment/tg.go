package telegramhandler

import "net/http"

// GroupPortHandler defines the HTTP handler methods
// for Telegram vehicle-group operations.
type GroupPortHandler interface {
	RegisterGroup(
		w http.ResponseWriter,
		r *http.Request,
	)

	GetGroupByVehicleID(
		w http.ResponseWriter,
		r *http.Request,
	)

	RemoveGroupByVehicleID(
		w http.ResponseWriter,
		r *http.Request,
	)

	SendVehicleLocation(
		w http.ResponseWriter,
		r *http.Request,
	)
}
