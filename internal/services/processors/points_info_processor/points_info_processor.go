package pointsinfoprocessor

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type pointsService interface {
	UpsertPointInfo(ctx context.Context, pointInfos []*models.PointInfo) error
}

type PointsInfoProcessor struct {
	pointsService pointsService
}

func NewPointsInfoProcessor(pointsService pointsService) *PointsInfoProcessor {
	return &PointsInfoProcessor{
		pointsService: pointsService,
	}
}
