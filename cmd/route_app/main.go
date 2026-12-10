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

	redisStorage := bootstrap.InitRedisStorage(cfg)
	routeService := bootstrap.InitRouteService(redisStorage, nil, cfg)
	routeApi := bootstrap.InitRouteServiceAPI(routeService)

	bootstrap.RouteAppRun(*routeApi) //consumer
}
