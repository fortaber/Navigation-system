package bootstrap

import (
	"context"

	"github.com/fortaber/Navigation-system/config"
	"github.com/fortaber/Navigation-system/internal/services/pointsService"
	"github.com/fortaber/Navigation-system/internal/storage/pgstorage"
)

func InitPointsService(storage *pgstorage.PGstorage, cfg *config.Config) *pointsService.PointsService {

	return pointsService.NewPointsService(context.Background(), storage, cfg.PointsServiceSettings.MinNameLen, cfg.PointsServiceSettings.MaxNameLen)
}
