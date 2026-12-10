package points_service_api

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
	proto_models "github.com/fortaber/Navigation-system/internal/pb/models"
	"github.com/fortaber/Navigation-system/internal/pb/points_api"
	"github.com/samber/lo"
)

func (s *PointsServiceAPI) UpsertPoints(ctx context.Context, req *points_api.PointsUpsertRequest) (*points_api.PointsUpsertResponse, error) {
	err := s.pointsService.UpsertPoints(ctx, mapPoints(req.Points))
	if err != nil {
		return &points_api.PointsUpsertResponse{}, err
	}
	return &points_api.PointsUpsertResponse{}, nil
}

func mapPoints(points []*proto_models.PointsUpsertModel) []*models.Point {
	return lo.Map(points, func(s *proto_models.PointsUpsertModel, _ int) *models.Point {
		return &models.Point{
			Name: s.Name,
			Type: s.Type,
			Lati: s.Lati,
			Long: s.Long,
		}
	})
}
