package telegramhandler

import "net/http"

type TelegramHandler interface {

	// Telegram group management
	RegisterGroup(w http.ResponseWriter, r *http.Request)
	UpdateGroup(w http.ResponseWriter, r *http.Request)
	// GetAllGroup(w http.ResponseWriter, r *http.Request)
	GetAllGroups(w http.ResponseWriter, r *http.Request)
	DeleteGroup(w http.ResponseWriter, r *http.Request)

	// Vehicle and Telegram group mapping
	LinkVehicleToGroup(w http.ResponseWriter, r *http.Request)
	UpdateVehicleGroup(w http.ResponseWriter, r *http.Request)
	GetVehicleGroup(w http.ResponseWriter, r *http.Request)
	GetGroupVehicles(w http.ResponseWriter, r *http.Request)
	UnlinkVehicleFromGroup(w http.ResponseWriter, r *http.Request)

	// Mapping status management
	EnableVehicleGroup(w http.ResponseWriter, r *http.Request)
	DisableVehicleGroup(w http.ResponseWriter, r *http.Request)

	// Vehicle location
	// SendVehicleLocation(w http.ResponseWriter, r *http.Request)
}

// // GroupPortHandler defines the HTTP handler methods
// // for Telegram vehicle-group operations.
// type GroupPortHandler interface {
// 	RegisterGroup(
// 		w http.ResponseWriter,
// 		r *http.Request,
// 	)

// 	GetGroupByVehicleID(
// 		w http.ResponseWriter,
// 		r *http.Request,
// 	)

// 	RemoveGroupByVehicleID(
// 		w http.ResponseWriter,
// 		r *http.Request,
// 	)

// 	SendVehicleLocation(
// 		w http.ResponseWriter,
// 		r *http.Request,
// 	)
// }
