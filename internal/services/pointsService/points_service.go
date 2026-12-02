package pointsService

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type PointsService struct {
	PointsStorage PointsStorage
}

type PointsStorage interface {
	// GetPointsInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PointInfo, error)
	UpsertPointInfo(ctx context.Context, pointInfos []*models.PointInfo) error
}

func NewPointsService(ctx context.Context, storage PointsStorage) *PointsService {
	return &PointsService{
		PointsStorage: storage,
	}
}

func (s *PointsService) UpsertPointInfo(ctx context.Context, pointInfos []*models.PointInfo) error {
	return s.PointsStorage.UpsertPointInfo(ctx, pointInfos)
}

