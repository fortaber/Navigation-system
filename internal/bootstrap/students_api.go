package bootstrap

import (
	server "github.com/fortaber/Navigation-system/internal/api/points_service_api"
	"github.com/fortaber/Navigation-system/internal/services/pointsService"
)

func InitPointsServiceAPI(pointsService *pointsService.PointsService) *server.PointsServiceAPI {
	return server.NewPointsServiceAPI(pointsService)
}
