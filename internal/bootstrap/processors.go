package bootstrap

import (
	"github.com/fortaber/Navigation-system/internal/services/pointsService"
	pointsprocessor "github.com/fortaber/Navigation-system/internal/services/processors/points_processor"
)

func InitPointsProcessor(pointsService *pointsService.PointsService) *pointsprocessor.PointsProcessor {
	return pointsprocessor.NewPointsProcessor(pointsService)
}
