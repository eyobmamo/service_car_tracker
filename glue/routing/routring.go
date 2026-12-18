package routing

import (
	"net/http"

	authhandler "ST/handler/auth"
	ownerhandler "ST/interface/handler"
	locationhandler "ST/interface/handler/location"
	telegramhandler "ST/interface/handler/telegram_group_managment"
	vehiclehandler "ST/interface/handler/vichel"

	authhandler_port "ST/interface/handler/auth"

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

func InitLocationRoutes(router chi.Router, location locationhandler.LocationPortHandler, middleware authhandler.AuthMiddleware) {
	RegisterRoutes(router, []Route{
		// {Method: http.MethodGet, Path: "/", Handler: location.DriverPage, Middlewares: []func(http.Handler) http.Handler{
		// 	middleware.AuthenticateToken,
		// 	middleware.AccessControl([]string{"owner", "admin"}),
		// }},
		{Method: http.MethodPost, Path: "/api/location", Handler: location.UpdateLocation, Middlewares: []func(http.Handler) http.Handler{
			middleware.AuthenticateToken,
			middleware.AccessControl([]string{"owner", "admin"}),
		}},
		{Method: http.MethodGet, Path: "/api/location", Handler: location.GetLocation, Middlewares: []func(http.Handler) http.Handler{
			middleware.AuthenticateToken,
			middleware.AccessControl([]string{"owner", "admin"}),
		}},
		{Method: http.MethodGet, Path: "/map", Handler: location.MapPage, Middlewares: []func(http.Handler) http.Handler{
			middleware.AuthenticateToken,
			middleware.AccessControl([]string{"owner", "admin"}),
		}},
		{Method: http.MethodGet, Path: "/healthz", Handler: location.HealthCheck, Middlewares: []func(http.Handler) http.Handler{
			middleware.AuthenticateToken,
			middleware.AccessControl([]string{"owner", "admin"}),
		}},
	})
}

func InitOwnerRoutes(router chi.Router, owner ownerhandler.OwnerPortHandler, middleware authhandler.AuthMiddleware) {
	RegisterRoutes(router, []Route{
		{Method: http.MethodPost, Path: "/owners", Handler: owner.CreateOwner, Middlewares: nil},
		{Method: http.MethodGet, Path: "/owners", Handler: owner.ListOwners, Middlewares: []func(http.Handler) http.Handler{
			middleware.AuthenticateToken,
			middleware.AccessControl([]string{"owner", "admin"}),
		}},
	})
	router.Route("/owners", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{Method: http.MethodPost, Path: "/", Handler: owner.CreateOwner, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodGet, Path: "/", Handler: owner.ListOwners, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodGet, Path: "/{id}", Handler: owner.GetOwnerByID, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodPut, Path: "/{id}", Handler: owner.UpdateOwner, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodPatch, Path: "/{id}/status", Handler: owner.UpdateOwnerStatus, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodDelete, Path: "/{id}", Handler: owner.DeleteOwner, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
		})
	})
}

func InitVehicleRoutes(router chi.Router, vehicle vehiclehandler.VehiclePortHandler, middleware authhandler.AuthMiddleware) {
	RegisterRoutes(router, []Route{
		{Method: http.MethodPost, Path: "/vehicles", Handler: vehicle.RegisterVehicle, Middlewares: []func(http.Handler) http.Handler{
			// middleware.AuthenticateToken,
			// middleware.AccessControl([]string{"owner", "admin"}),
		}},
		{Method: http.MethodGet, Path: "/vehicles", Handler: vehicle.ListVehicles, Middlewares: []func(http.Handler) http.Handler{
			// middleware.AuthenticateToken,
			// middleware.AccessControl([]string{"owner", "admin"}),
		}},
	})
	router.Route("/vehicles", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{Method: http.MethodPost, Path: "/", Handler: vehicle.RegisterVehicle, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodGet, Path: "/", Handler: vehicle.ListVehicles, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodGet, Path: "/{id}", Handler: vehicle.GetVehicleByID, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodPut, Path: "/{id}", Handler: vehicle.UpdateVehicle, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodPatch, Path: "/{id}/status", Handler: vehicle.UpdateVehicleStatus, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
			{Method: http.MethodDelete, Path: "/{id}", Handler: vehicle.DeleteVehicle, Middlewares: []func(http.Handler) http.Handler{
				// middleware.AuthenticateToken,
				// middleware.AccessControl([]string{"owner", "admin"}),
			}},
		})
	})
}

// func InitTelegramGroupRoutes(
// 	router chi.Router,	
// 	group telegramhandler.TelegramHandler,
// 	middleware authhandler.AuthMiddleware,
// ) {
// 	router.Route("/vehicles/{vehicleId}/telegram", func(r chi.Router) {
// 		RegisterRoutes(r, []Route{
// 			{
// 				Method:      http.MethodPost,
// 				Path:        "/group",
// 				Handler:     group.RegisterGroup,
// 				Middlewares: []func(http.Handler) http.Handler{
// 					// middleware.AuthenticateToken,
// 					// middleware.AccessControl([]string{"owner", "admin"}),
// 				},
// 			},
// 			{
// 				Method:      http.MethodGet,
// 				Path:        "/group",
// 				Handler:     group.GetGroupByVehicleID,
// 				Middlewares: []func(http.Handler) http.Handler{
// 					// middleware.AuthenticateToken,
// 					// middleware.AccessControl([]string{"owner", "admin"}),
// 				},
// 			},
// 			{
// 				Method:      http.MethodDelete,
// 				Path:        "/group",
// 				Handler:     group.RemoveGroupByVehicleID,
// 				Middlewares: []func(http.Handler) http.Handler{
// 					// middleware.AuthenticateToken,
// 					// middleware.AccessControl([]string{"owner", "admin"}),
// 				},
// 			},
// 			{
// 				Method:      http.MethodPost,
// 				Path:        "/location",
// 				Handler:     group.SendVehicleLocation,
// 				Middlewares: []func(http.Handler) http.Handler{
// 					// middleware.AuthenticateToken,
// 					// middleware.AccessControl([]string{"owner", "admin"}),
// 				},
// 			},
// 		})
// 	})
// }

func InitTelegramGroupRoutes(
	router chi.Router,
	group telegramhandler.TelegramHandler,
	middleware authhandler.AuthMiddleware,
) {
	adminMiddlewares := []func(http.Handler) http.Handler{
		// middleware.AuthenticateToken,
		// middleware.AccessControl([]string{"owner", "admin"}),
	}

	staffMiddlewares := []func(http.Handler) http.Handler{
		// middleware.AuthenticateToken,
		// middleware.AccessControl([]string{"owner", "admin", "dispatcher"}),
	}

	// Telegram group management
	router.Route("/telegram/groups", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{
				Method:      http.MethodPost,
				Path:        "/",
				Handler:     group.RegisterGroup,
				Middlewares: adminMiddlewares,
			},
			{
				Method:      http.MethodGet,
				Path:        "/",
				Handler:     group.GetAllGroups,
				Middlewares: staffMiddlewares,
			},
			{
				Method:      http.MethodGet,
				Path:        "/{groupId}",
				Handler:     group.GetAllGroups,
				Middlewares: staffMiddlewares,
			},
			{
				Method:      http.MethodPut,
				Path:        "/{groupId}",
				Handler:     group.UpdateGroup,
				Middlewares: adminMiddlewares,
			},
			{
				Method:      http.MethodDelete,
				Path:        "/{groupId}",
				Handler:     group.DeleteGroup,
				Middlewares: adminMiddlewares,
			},
			{
				Method:      http.MethodGet,
				Path:        "/{groupId}/vehicles",
				Handler:     group.GetGroupVehicles,
				Middlewares: staffMiddlewares,
			},
		})
	})

	// Vehicle and Telegram group mapping & status management
	router.Route("/vehicles/{vehicleId}/telegram", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{
				Method:      http.MethodPost,
				Path:        "/group",
				Handler:     group.LinkVehicleToGroup,
				Middlewares: adminMiddlewares,
			},
			{
				Method:      http.MethodPut,
				Path:        "/group",
				Handler:     group.UpdateVehicleGroup,
				Middlewares: adminMiddlewares,
			},
			{
				Method:      http.MethodGet,
				Path:        "/group",
				Handler:     group.GetVehicleGroup,
				Middlewares: staffMiddlewares,
			},
			{
				Method:      http.MethodDelete,
				Path:        "/group",
				Handler:     group.UnlinkVehicleFromGroup,
				Middlewares: adminMiddlewares,
			},
			{
				Method:      http.MethodPatch,
				Path:        "/group/enable",
				Handler:     group.EnableVehicleGroup,
				Middlewares: adminMiddlewares,
			},
			{
				Method:      http.MethodPatch,
				Path:        "/group/disable",
				Handler:     group.DisableVehicleGroup,
				Middlewares: adminMiddlewares,
			},
		})
	})
}

// InitAuthRoutes initializes authentication routes.
func InitAuthRoutes(
	router chi.Router,
	handler authhandler_port.AuthHandler,
	middleware authhandler.AuthMiddleware,
) {
	router.Route("/auth", func(r chi.Router) {
		RegisterRoutes(r, []Route{
			{
				Method:  http.MethodPost,
				Path:    "/register",
				Handler: handler.Register,
			},
			{
				Method:  http.MethodPost,
				Path:    "/login",
				Handler: handler.Login,
			},
			{
				Method:  http.MethodPost,
				Path:    "/refresh",
				Handler: handler.RefreshToken,
			},
			{
				Method:  http.MethodPut,
				Path:    "/update",
				Handler: handler.Update,
				Middlewares: []func(http.Handler) http.Handler{
					middleware.AuthenticateToken,
				},
			},
			{
				Method:  http.MethodPost,
				Path:    "/logout",
				Handler: handler.Logout,
				Middlewares: []func(http.Handler) http.Handler{
					middleware.AuthenticateToken,
				},
			},
		})
	})
}
