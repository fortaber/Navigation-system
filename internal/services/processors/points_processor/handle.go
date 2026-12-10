package pointsprocessor

import (
	"context"
)

func (p *PointsProcessor) Handle(ctx context.Context, ID uint64) error {
	// отправить результат назад в kafka
	pointWithRoads, err := p.pointsService.GetPointWithRoadsByID(ctx, ID)
	if err != nil {
		return err
	}
	err = p.pointswithroadsproducer.Produce(ctx, pointWithRoads)
	return err
}
