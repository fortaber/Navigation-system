package bootstrap

import (
	"github.com/fortaber/Navigation-system/config"
	"github.com/fortaber/Navigation-system/internal/storage/pgstorage"
	"github.com/fortaber/Navigation-system/internal/services/pointsService"
)


func InitPointsService(storage *pgstorage.PGstorage, cfg *config.Config) *pointsService.PointsService {
	return &pointsService.PointsService{
		Storage: storage,
		Cfg:     cfg,
	}
}