package pointsupsertconsumer

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type pointsProcessor interface {
	Handle(ctx context.Context, point *models.Point) error
}

type PointsUpsertConsumer struct {
	pointsProcessor pointsProcessor
	kafkaBroker     []string
	topicName       string
}

func NewPointsUpsertConsumer(pointsProcessor pointsProcessor, kafkaBroker []string, topicName string) *PointsUpsertConsumer {
	return &PointsUpsertConsumer{
		pointsProcessor: pointsProcessor,
		kafkaBroker:     kafkaBroker,
		topicName:       topicName,
	}
}
