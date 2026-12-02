package pointsService

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (s *PointsService) GetPointsInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PointInfo, error) {
	return s.PointsStorage.GetPointsInfoByIDs(ctx, IDs)
}
