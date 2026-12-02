package bootstrap

import (
	"fmt"

	"github.com/fortaber/Navigation-system/config"
	studentsinfoupsertconsumer "github.com/fortaber/Navigation-system/internal/consumer/points_Info_upsert_consumer"
	studentsinfoprocessor "github.com/fortaber/Navigation-system/internal/services/processors/points_info_processor"
)

func InitPointsInfoUpsertConsumer(cfg *config.Config, pointsInfoProcessor *studentsinfoprocessor.PointsInfoProcessor) *studentsinfoupsertconsumer.PointsInfoUpsertConsumer {
	kafkaBrockers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return studentsinfoupsertconsumer.NewPointsInfoUpsertConsumer(pointsInfoProcessor, kafkaBrockers, cfg.Kafka.PointsInfoUpsertTopicName)
}
