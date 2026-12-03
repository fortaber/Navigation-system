package pointsprocessor

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (p *PointsProcessor) Handle(ctx context.Context, point *models.Point) error {
	return p.pointsService.UpsertPoints(ctx, []*models.Point{point})
}
