package initiater

import (
	
	ownerport "ST/interface/service"
	auth_service_interface "ST/interface/service/auth"
	tracker_service_port "ST/interface/service/location"
	telegramGroupPort "ST/interface/service/telegram"
	vehicleport "ST/interface/service/vehicle"
	auth_service "ST/service/auth"
	ownerservice "ST/service/owner"
	TG_service "ST/service/telegram"
	tracker_service "ST/service/tracker"
	vehicleservice "ST/service/vehicle"
	telegramBotPort "ST/interface/persistance/telegram_group"
	"time"
)

type ServiceLayer struct {
	Owner         ownerport.OwnerPortService
	Vehicle       vehicleport.VehiclePortService
	telegramGroup telegramGroupPort.GroupService
	tracker       tracker_service_port.LocationTracker
	// telegramMapping telegramGroupPort.MappingService
	auth          auth_service_interface.AuthService
	TelegramBot      telegramBotPort.TelegramLocationPort
}

func InitServiceLayer(persistence PersistanceLayer, locationSender telegramBotPort.TelegramLocationPort) ServiceLayer {
	groupService, err := TG_service.NewTelegramServices(persistence.telegramGroup,persistence.telegramMapping, persistence.vehicle)
	if err != nil {
		panic(err)
	}

	trackerService, err := tracker_service.NewTracker(persistence.vehicle, persistence.tracker, persistence.telegramGroup, persistence.telegramMapping, locationSender, 5*time.Second)
	if err != nil {
		panic(err)
	}
	return ServiceLayer{
		Owner:         ownerservice.NewOwnerService(persistence.owner),
		Vehicle:       vehicleservice.NewVehicleService(persistence.vehicle),
		telegramGroup: groupService,
		auth:          auth_service.NewAuthService(persistence.auth, persistence.tokenProvider),
		tracker: trackerService,
	}
}
