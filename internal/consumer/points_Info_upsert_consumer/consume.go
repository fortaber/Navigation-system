package pointsinfoupsertconsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *PointsInfoUpsertConsumer) Consume(ctx context.Context) {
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
			slog.Error("PointsInfoUpsertConsumer.consume error", "error", err.Error())
		}
		var pointsInfo *models.PointsInfo
		err = json.Unmarshal(msg.Value, &pointsInfo)
		if err != nil {
			slog.Error("parce", "error", err)
			continue
		}
		err = c.pointsInfoProcessor.Handle(ctx, pointsInfo)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}

}
