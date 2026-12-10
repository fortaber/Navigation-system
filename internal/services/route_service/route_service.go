package route_service

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

type RouteService struct {
	routeStorage     RouteStorage
	pointsProvider PointInfoProvider
}

type RouteStorage interface {
	UpsertRoute(ctx context.Context, route *models.Route) error
	GetRouteByKey(ctx context.Context, key string) (*models.Route, error)
}

type PointInfoProvider interface {
	// GetPointWithRoadsByID(ctx context.Context, id uint64) (*models.PointWithRoads, error)
}

func NewRouteService(ctx context.Context, storage RouteStorage, pointProvider PointInfoProvider) *RouteService {
	return &RouteService{
		routeStorage: storage,
		pointsProvider: pointProvider,
	}
}
