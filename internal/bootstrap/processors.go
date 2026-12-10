package bootstrap

import (
	pointsproducer "github.com/fortaber/Navigation-system/internal/producer/points_producer"
	"github.com/fortaber/Navigation-system/internal/services/pointsService"
	pointsprocessor "github.com/fortaber/Navigation-system/internal/services/processors/points_processor"
)

func InitPointsProcessor(pointsService *pointsService.PointsService, pointswithroadsproducer *pointsproducer.PointsWithRoadsProducer) *pointsprocessor.PointsProcessor {
	return pointsprocessor.NewPointsProcessor(pointsService, pointswithroadsproducer)
}
