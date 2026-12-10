package pointsService

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (s *PointsService) UpsertPoints(ctx context.Context, points []*models.Point) error {
	if err := s.validatePoints(points); err != nil {
		return err
	}
	return s.PointsStorage.UpsertPoints(ctx, points)
}

func (s *PointsService) GetPointsByIDs(ctx context.Context, IDs []uint64) ([]*models.Point, error) {
	return s.PointsStorage.GetPointsByIDs(ctx, IDs)
}

func (s *PointsService) GetPointWithRoadsByID(ctx context.Context, ID uint64) (*models.PointWithRoads, error) {
	return s.PointsStorage.GetPointWithRoadsByID(ctx, ID)
}

func (s *PointsService) UpsertRoads(ctx context.Context, roads []*models.Road) error {
	if err := s.validateRoads(roads); err != nil {
		return err
	}
	return s.PointsStorage.UpsertRoads(ctx, roads)
}
