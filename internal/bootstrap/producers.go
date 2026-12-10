package bootstrap

import (
	"fmt"

	"github.com/fortaber/Navigation-system/config"
	pointsproducer "github.com/fortaber/Navigation-system/internal/producer/points_producer"
)

func InitPointsWithRoadsProducer(cfg *config.Config) *pointsproducer.PointsWithRoadsProducer {
	kafkaBrockers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return pointsproducer.NewPointsWithRoadsProducer(kafkaBrockers, cfg.Kafka.PointWithRoadsTopicName)
}
