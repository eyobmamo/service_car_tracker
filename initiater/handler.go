package initiater

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"ST/glue/routing"
	middleware "ST/handler/auth"
	ownerhandler "ST/handler/owner"
	telegram_handler "ST/handler/telegram"
	vehiclehandler "ST/handler/vichel"
	trackinghandlerPort "ST/interface/handler/location"
	tracking_handler "ST/handler/tracking"
	ownerport "ST/interface/handler"
	telegramHandlerPort "ST/interface/handler/telegram_group_managment"
	vehicleport "ST/interface/handler/vichel"
	"ST/platform/logger"
)

type HandlerLayer struct {
	Owner    ownerport.OwnerPortHandler
	Vehicle  vehicleport.VehiclePortHandler
	telegram telegramHandlerPort.TelegramHandler
	tracking trackinghandlerPort.LocationPortHandler
}

func InitHandlerLayer(serviceLayer ServiceLayer, log logger.Logger) HandlerLayer {
	return HandlerLayer{
		Owner:    ownerhandler.NewOwnerHandler(serviceLayer.Owner, log),
		Vehicle:  vehiclehandler.NewVehicleHandler(serviceLayer.Vehicle),
		telegram: telegram_handler.NewGroupHandler(serviceLayer.telegramGroup),
		tracking: tracking_handler.NewTrackingHandler(serviceLayer.tracker, serviceLayer.telegramGroup, log),
	}
}

func InitRouter(handlers HandlerLayer, cfg config, logger logger.Logger) http.Handler {
	router := chi.NewRouter()
	middleware := middleware.InitAuthMiddleware(cfg.JWTSecretKey, cfg.Key, cfg.Iv, logger)

	routing.InitLocationRoutes(router, handlers.tracking, middleware)
	if handlers.Owner != nil {
		routing.InitOwnerRoutes(router, handlers.Owner, middleware)
	}

	if handlers.Vehicle != nil {
		routing.InitVehicleRoutes(router, handlers.Vehicle, middleware)
	}

	if handlers.telegram != nil {
		routing.InitTelegramGroupRoutes(router, handlers.telegram, middleware)
	}

	return router
}
