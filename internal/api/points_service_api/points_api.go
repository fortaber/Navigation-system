package points_service_api

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/fortaber/Navigation-system/internal/pb/points_api"
)

type pointsService interface {
	GetPointsByIDs(ctx context.Context, IDs []uint64) ([]*models.Point, error)
	UpsertPoints(ctx context.Context, points []*models.Point) error
	GetPointWithRoadsByID(ctx context.Context, ID uint64) (*models.PointWithRoads, error)
	UpsertRoads(ctx context.Context, roads []*models.Road) error
}

// PointsServiceAPI реализует grpc PointsServiceServer
type PointsServiceAPI struct {
	points_api.UnimplementedPointsServiceServer
	pointsService pointsService
}

func NewPointsServiceAPI(pointsService pointsService) *PointsServiceAPI {
	return &PointsServiceAPI{
		pointsService: pointsService,
	}
}
