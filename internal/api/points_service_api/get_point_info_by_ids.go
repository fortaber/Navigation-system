package points_service_api

import (
	"context"
	"log"

	"github.com/fortaber/Navigation-system/internal/models"
	proto_models "github.com/fortaber/Navigation-system/internal/pb/models"
	"github.com/fortaber/Navigation-system/internal/pb/points_api"
	"github.com/samber/lo"
)

func (s *PointsServiceAPI) GetPointsByIDs(ctx context.Context, req *points_api.GetPointsByIDsRequest) (*points_api.GetPointsByIDsResponse, error) {
	log.Printf("Received request with IDs: %v", req.Ids)

	responce, err := s.pointsService.GetPointsByIDs(ctx, req.Ids)
	if err != nil {
		return &points_api.GetPointsByIDsResponse{}, err
	}
	return &points_api.GetPointsByIDsResponse{Points: mapPointsByResponce(responce)}, nil
}

func mapPointsByResponce(studentInfo []*models.Point) []*proto_models.PointsModel {
	return lo.Map(studentInfo, func(s *models.Point, _ int) *proto_models.PointsModel {
		return &proto_models.PointsModel{
			Id:   s.ID,
			Name: s.Name,
			Type: s.Type,
			Lati: s.Lati,
			Long: s.Long,
		}
	})
}
