package pointsprocessor

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
	pointsproducer "github.com/fortaber/Navigation-system/internal/producer/points_producer"
)

type pointsService interface {
	GetPointWithRoadsByID(ctx context.Context, ID uint64) (*models.PointWithRoads, error)
}

type PointsProcessor struct {
	pointsService           pointsService
	pointswithroadsproducer *pointsproducer.PointsWithRoadsProducer
}

func NewPointsProcessor(pointsService pointsService, pointswithroadsproducer *pointsproducer.PointsWithRoadsProducer) *PointsProcessor {
	return &PointsProcessor{
		pointsService:           pointsService,
		pointswithroadsproducer: pointswithroadsproducer,
	}
}
