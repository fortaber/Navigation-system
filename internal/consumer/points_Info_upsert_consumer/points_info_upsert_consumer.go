package pointsinfoupsertconsumer

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type pointsInfoProcessor interface {
	Handle(ctx context.Context, pointsInfo *models.PointsInfo) error
}

type PointsInfoUpsertConsumer struct {
	pointsInfoProcessor pointsInfoProcessor
	kafkaBroker         []string
	topicName           string
}

func NewPointsInfoUpsertConsumer(pointsInfoProcessor pointsInfoProcessor, kafkaBroker []string, topicName string) *PointsInfoUpsertConsumer {
	return &PointsInfoUpsertConsumer{
		pointsInfoProcessor: pointsInfoProcessor,
		kafkaBroker:           kafkaBroker,
		topicName:             topicName,
	}
}
