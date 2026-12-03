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
}

func NewPointsService(ctx context.Context, storage PointsStorage) *PointsService {
	return &PointsService{
		PointsStorage: storage,
	}
}

func (s *PointsService) UpsertPoints(ctx context.Context, points []*models.Point) error {
	if err := s.validateInfo(points); err != nil {
		return err
	}
	return s.PointsStorage.UpsertPoints(ctx, points)
}

func (s *PointsService) GetPointsByIDs(ctx context.Context, IDs []uint64) ([]*models.Point, error) {
	return s.PointsStorage.GetPointsByIDs(ctx, IDs)
}
