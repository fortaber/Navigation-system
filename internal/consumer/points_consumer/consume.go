package pointsconsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

func (c *GetPointsWithRoadsConsumer) Consume(ctx context.Context) {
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
			continue
		}
		var pointId uint64
		err = json.Unmarshal(msg.Value, &pointId)
		if err != nil {
			slog.Error("parce", "error", err)
			continue
		}
		err = c.pointsProcessor.Handle(ctx, pointId)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}

}
