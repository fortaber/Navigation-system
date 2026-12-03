package pointsupsertconsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *PointsUpsertConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "PointsService_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("PointsUpsertConsumer.consume error", "error", err.Error())
		}
		var point *models.Point
		err = json.Unmarshal(msg.Value, &point)
		if err != nil {
			slog.Error("parce", "error", err)
			continue
		}
		err = c.pointsProcessor.Handle(ctx, point)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}

}
