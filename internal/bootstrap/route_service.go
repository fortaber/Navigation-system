package bootstrap

import (
	"context"

	"github.com/fortaber/Navigation-system/config"
	"github.com/fortaber/Navigation-system/internal/services/route_service"
	redis_storage "github.com/fortaber/Navigation-system/internal/storage/redis_storage"
)

func InitRouteService(storage *redis_storage.RedisStorage, pointProvider route_service.PointInfoProvider, cfg *config.Config) *route_service.RouteService {
	return route_service.NewRouteService(context.Background(), storage, pointProvider)
}
