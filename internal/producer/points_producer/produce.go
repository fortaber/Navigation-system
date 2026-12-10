package pointsproducer

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *PointsWithRoadsProducer) Produce(ctx context.Context, point *models.PointWithRoads) error {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(c.address...),
		Topic:    c.topicName,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	if point == nil {
		return fmt.Errorf("point with roads must not be nil")
	}
	value, err := json.Marshal(point)
	if err != nil {
		return fmt.Errorf("marshal point with roads: %w", err)
	}

	err = writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatUint(point.ID, 10)),
		Value: value,
	})
	if err != nil {
		return fmt.Errorf("write point with roads to kafka: %w", err)
	}
	return nil
}
