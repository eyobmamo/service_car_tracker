package initiater

import (
	telegramGroupLogic "ST/interface/persistance/telegram_group"
	ownerport "ST/interface/service"
	telegramGroupPort "ST/interface/service/telegram"
	vehicleport "ST/interface/service/vehicle"
	"ST/service"
	ownerservice "ST/service/owner"
	vehicleservice "ST/service/vehicle"
)

type ServiceLayer struct {
	Owner         ownerport.OwnerPortService
	Vehicle       vehicleport.VehiclePortService
	telegramGroup telegramGroupPort.GroupService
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
	}
}
