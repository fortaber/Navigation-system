package main

import (
	"fmt"
	"os"

	"github.com/fortaber/Navigation-system/config"
	"github.com/fortaber/Navigation-system/internal/bootstrap"
)

func main() {

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	storage := bootstrap.InitPGStorage(cfg)
	pointsService := bootstrap.InitPointsService(storage, cfg)
	pointsWithRoadsProducer := bootstrap.InitPointsWithRoadsProducer(cfg)
	pointsProcessor := bootstrap.InitPointsProcessor(pointsService, pointsWithRoadsProducer)
	pointsWithRoadsConsumer := bootstrap.InitPointsWithRoadsConsumer(cfg, pointsProcessor)
	pointsApi := bootstrap.InitPointsServiceAPI(pointsService)

	bootstrap.PointsAppRun(*pointsApi, pointsWithRoadsConsumer)
}
