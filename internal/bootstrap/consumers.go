package bootstrap

import (
	"fmt"

	"github.com/fortaber/Navigation-system/config"
	pointsupsertconsumer "github.com/fortaber/Navigation-system/internal/consumer/points_upsert_consumer"
	pointsprocessor "github.com/fortaber/Navigation-system/internal/services/processors/points_processor"
)

func InitPointsUpsertConsumer(cfg *config.Config, pointsProcessor *pointsprocessor.PointsProcessor) *pointsupsertconsumer.PointsUpsertConsumer {
	kafkaBrockers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return pointsupsertconsumer.NewPointsUpsertConsumer(pointsProcessor, kafkaBrockers, cfg.Kafka.PointsUpsertTopicName)
}
