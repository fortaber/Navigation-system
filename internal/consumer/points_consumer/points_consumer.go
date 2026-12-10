package pointsconsumer

import (
	"context"
)

type pointsProcessor interface {
	Handle(ctx context.Context, ID uint64) error
}

type GetPointsWithRoadsConsumer struct {
	pointsProcessor pointsProcessor
	kafkaBroker     []string
	topicName       string
}

func NewGetPointsWithRoadsConsumer(pointsProcessor pointsProcessor, kafkaBroker []string, topicName string) *GetPointsWithRoadsConsumer {
	return &GetPointsWithRoadsConsumer{
		pointsProcessor: pointsProcessor,
		kafkaBroker:     kafkaBroker,
		topicName:       topicName,
	}
}
