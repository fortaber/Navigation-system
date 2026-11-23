package pointsService

import (
	"github.com/fortaber/Navigation-system/internal/storage/pgstorage"
)

func (s *PointsService) addPoint() {
	p, _ := pgstorage.NewPGStorge("")
	p.UpsertPointInfo()
}
