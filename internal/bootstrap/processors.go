package bootstrap

import (
	pointsinfoprocessor "github.com/fortaber/Navigation-system/internal/services/processors/points_info_processor"
	"github.com/fortaber/Navigation-system/internal/services/pointsService"
)

func InitPointsInfoProcessor(pointsService *pointsService.PointsService) *pointsinfoprocessor.PointsInfoProcessor {
	return pointsinfoprocessor.NewPointsInfoProcessor(pointsService)
}
