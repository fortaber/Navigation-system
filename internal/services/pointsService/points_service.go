package pointsService

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type PointsService struct {
	PointsStorage PointsStorage
}

type PointsStorage interface {
	GetPointsByIDs(ctx context.Context, IDs []uint64) ([]*models.Point, error)
	UpsertPoints(ctx context.Context, pointInfos []*models.Point) error
	GetPointWithRoadsByID(ctx context.Context, ID uint64) (*models.PointWithRoads, error)
	UpsertRoads(ctx context.Context, roads []*models.Road) error
}

func NewPointsService(ctx context.Context, storage PointsStorage) *PointsService {
	return &PointsService{
		PointsStorage: storage,
	}
}
