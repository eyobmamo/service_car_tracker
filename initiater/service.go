package initiater

import (
	telegramGroupLogic "ST/interface/persistance/telegram_group"
	ownerport "ST/interface/service"
	auth_service_interface "ST/interface/service/auth"
	telegramGroupPort "ST/interface/service/telegram"
	vehicleport "ST/interface/service/vehicle"
	"ST/service"
	auth_service "ST/service/auth"
	ownerservice "ST/service/owner"
	vehicleservice "ST/service/vehicle"
)

type ServiceLayer struct {
	Owner         ownerport.OwnerPortService
	Vehicle       vehicleport.VehiclePortService
	telegramGroup telegramGroupPort.GroupService
	auth          auth_service_interface.AuthService
}

func InitServiceLayer(persistence PersistanceLayer, locationSender telegramGroupLogic.TelegramLocationPort) ServiceLayer {
	groupService, err := service.NewGroupService(persistence.telegramGroup, persistence.vehicle, locationSender)
	if err != nil {
		panic(err)
	}
	return ServiceLayer{
		Owner:         ownerservice.NewOwnerService(persistence.owner),
		Vehicle:       vehicleservice.NewVehicleService(persistence.vehicle),
		telegramGroup: groupService,
		auth:          auth_service.NewAuthService(persistence.auth, persistence.tokenProvider),
	}
}
