package pointsinfoprocessor

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (p *PointsInfoProcessor) Handle(ctx context.Context, pointsInfo *models.PointInfo) error {
	return p.pointsService.UpsertPointInfo(ctx, []*models.PointInfo{pointsInfo})
}
