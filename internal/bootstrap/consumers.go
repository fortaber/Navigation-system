package bootstrap

import (
	"fmt"

	"github.com/fortaber/Navigation-system/config"
	pointswithroadsconsumer "github.com/fortaber/Navigation-system/internal/consumer/points_consumer"
	pointsprocessor "github.com/fortaber/Navigation-system/internal/services/processors/points_processor"
)

func InitPointsWithRoadsConsumer(cfg *config.Config, pointsProcessor *pointsprocessor.PointsProcessor) *pointswithroadsconsumer.GetPointsWithRoadsConsumer {
	kafkaBrockers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return pointswithroadsconsumer.NewGetPointsWithRoadsConsumer(pointsProcessor, kafkaBrockers, cfg.Kafka.GetPointWithRoadsTopicName)
}
