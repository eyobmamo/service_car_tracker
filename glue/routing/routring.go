package routing

import (
	"net/http"

	ownerhandler "ST/interface/handler"
	locationhandler "ST/interface/handler/location"
	telegramhandler "ST/interface/handler/telegram_group_managment"
	vehiclehandler "ST/interface/handler/vichel"

	"github.com/go-chi/chi/v5"
)

type Route struct {
	Method      string
	Path        string
	Handler     http.HandlerFunc
	Middlewares []func(http.Handler) http.Handler
}

func RegisterRoutes(router chi.Router, routes []Route) {
	for _, route := range routes {
		handler := http.Handler(route.Handler)
		for i := len(route.Middlewares) - 1; i >= 0; i-- {
			handler = route.Middlewares[i](handler)
		}
		router.Method(route.Method, route.Path, handler)
	}
}

func InitLocationRoutes(router chi.Router, location locationhandler.LocationPortHandler) {
	RegisterRoutes(router, []Route{
		{Method: http.MethodGet, Path: "/", Handler: location.DriverPage},
		{Method: http.MethodPost, Path: "/api/location", Handler: location.UpdateLocation},
		{Method: http.MethodGet, Path: "/api/location", Handler: location.GetLocation},
		{Method: http.MethodGet, Path: "/map", Handler: location.MapPage},
		{Method: http.MethodGet, Path: "/healthz", Handler: location.HealthCheck},
	})
}

func InitOwnerRoutes(router chi.Router, owner ownerhandler.OwnerPortHandler) {
	RegisterRoutes(router, []Route{
		{Method: http.MethodPost, Path: "/owners", Handler: owner.CreateOwner},
		{Method: http.MethodGet, Path: "/owners", Handler: owner.ListOwners},
	})
	router.Route("/owners", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{Method: http.MethodPost, Path: "/", Handler: owner.CreateOwner},
			{Method: http.MethodGet, Path: "/", Handler: owner.ListOwners},
			{Method: http.MethodGet, Path: "/{id}", Handler: owner.GetOwnerByID},
			{Method: http.MethodPut, Path: "/{id}", Handler: owner.UpdateOwner},
			{Method: http.MethodPatch, Path: "/{id}/status", Handler: owner.UpdateOwnerStatus},
			{Method: http.MethodDelete, Path: "/{id}", Handler: owner.DeleteOwner},
		})
	})
}

func InitVehicleRoutes(router chi.Router, vehicle vehiclehandler.VehiclePortHandler) {
	RegisterRoutes(router, []Route{
		{Method: http.MethodPost, Path: "/vehicles", Handler: vehicle.RegisterVehicle},
		{Method: http.MethodGet, Path: "/vehicles", Handler: vehicle.ListVehicles},
	})
	router.Route("/vehicles", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{Method: http.MethodPost, Path: "/", Handler: vehicle.RegisterVehicle},
			{Method: http.MethodGet, Path: "/", Handler: vehicle.ListVehicles},
			{Method: http.MethodGet, Path: "/{id}", Handler: vehicle.GetVehicleByID},
			{Method: http.MethodPut, Path: "/{id}", Handler: vehicle.UpdateVehicle},
			{Method: http.MethodPatch, Path: "/{id}/status", Handler: vehicle.UpdateVehicleStatus},
			{Method: http.MethodDelete, Path: "/{id}", Handler: vehicle.DeleteVehicle},
		})
	})
}

func InitTelegramGroupRoutes(
	router chi.Router,
	group telegramhandler.GroupPortHandler,
) {
	router.Route("/vehicles/{id}/telegram", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{
				Method:  http.MethodPost,
				Path:    "/group",
				Handler: group.RegisterGroup,
			},
			{
				Method:  http.MethodGet,
				Path:    "/group",
				Handler: group.GetGroupByVehicleID,
			},
			{
				Method:  http.MethodDelete,
				Path:    "/group",
				Handler: group.RemoveGroupByVehicleID,
			},
			{
				Method:  http.MethodPost,
				Path:    "/location",
				Handler: group.SendVehicleLocation,
			},
		})
	})
}
