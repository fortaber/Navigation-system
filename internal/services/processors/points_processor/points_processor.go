package pointsprocessor

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type pointsService interface {
	UpsertPoints(ctx context.Context, point []*models.Point) error
	//getByID?
}

type PointsProcessor struct {
	pointsService pointsService
}

func NewPointsProcessor(pointsService pointsService) *PointsProcessor {
	return &PointsProcessor{
		pointsService: pointsService,
	}
}
