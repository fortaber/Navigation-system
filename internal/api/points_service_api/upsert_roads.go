package points_service_api

import (
	"context"

	"github.com/fortaber/Navigation-system/internal/models"
	proto_models "github.com/fortaber/Navigation-system/internal/pb/models"
	"github.com/fortaber/Navigation-system/internal/pb/points_api"
	"github.com/samber/lo"
)

func (s *PointsServiceAPI) UpsertRoads(ctx context.Context, req *points_api.RoadsUpsertRequest) (*points_api.RoadsUpsertResponse, error) {
	err := s.pointsService.UpsertRoads(ctx, mapRoads(req.Roads))
	if err != nil {
		return &points_api.RoadsUpsertResponse{}, err
	}
	return &points_api.RoadsUpsertResponse{}, nil
}

func mapRoads(roads []*proto_models.RoadModel) []*models.Road {
	return lo.Map(roads, func(r *proto_models.RoadModel, _ int) *models.Road {
		return &models.Road{
			Length:     r.Length,
			PointStart: r.StartPoint,
			PointEnd:   r.EndPoint,
		}
	})
}
