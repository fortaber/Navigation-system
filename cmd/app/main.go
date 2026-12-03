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
	pointsProcessor := bootstrap.InitPointsProcessor(pointsService)
	studentsinfoupsertconsumer := bootstrap.InitPointsUpsertConsumer(cfg, pointsProcessor)
	studentsApi := bootstrap.InitPointsServiceAPI(pointsService)

	bootstrap.AppRun(*studentsApi, studentsinfoupsertconsumer)
}
