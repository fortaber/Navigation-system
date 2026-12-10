package points_service_api

import (
	"context"
	"log"

	"github.com/fortaber/Navigation-system/internal/models"
	proto_models "github.com/fortaber/Navigation-system/internal/pb/models"
	"github.com/fortaber/Navigation-system/internal/pb/points_api"
	"github.com/samber/lo"
)

func (s *PointsServiceAPI) GetPointWithRoadsByID(ctx context.Context, req *points_api.GetPointWithRoadsByIDRequest) (*points_api.GetPointWithRoadsByIDResponse, error) {
	log.Printf("Received request with IDs: %v", req.Id)

	responce, err := s.pointsService.GetPointWithRoadsByID(ctx, req.Id)
	if err != nil {
		return &points_api.GetPointWithRoadsByIDResponse{}, err
	}
	return &points_api.GetPointWithRoadsByIDResponse{PointWithRoads: mapPointWithRoadsResponse(responce)}, nil
}

func mapPointWithRoadsResponse(point *models.PointWithRoads) *proto_models.PointWithRoadsModel {
	return &proto_models.PointWithRoadsModel{
		Id:    point.ID,
		Name:  point.Name,
		Type:  point.Type,
		Lati:  point.Lati,
		Long:  point.Long,
		ConnectedRoads: lo.Map(point.ConnectedRoads, func(road models.Road, _ int) *proto_models.RoadModel {
			return &proto_models.RoadModel{
				Length:     road.Length,
				StartPoint: road.PointStart,
				EndPoint:   road.PointEnd,
			}
		}),
	}
}
