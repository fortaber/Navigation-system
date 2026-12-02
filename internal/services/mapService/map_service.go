package mapService

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type MapService struct {
	PointsStorage MapStorage
}

type MapStorage interface {
	// GetPointsInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PointInfo, error)
	UpsertPointInfo(ctx context.Context, pointInfos []*models.PointInfo) error
}

func NewMapService(ctx context.Context, storage MapStorage) *MapService {
	return &MapService{
		PointsStorage: storage,
	}
}



// func (s *MapService) UpsertPointInfo(ctx context.Context, pointInfos []*models.PointInfo) error {
// 	return s.PointsStorage.UpsertPointInfo(ctx, pointInfos)
// }

