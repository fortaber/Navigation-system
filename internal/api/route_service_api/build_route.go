package route_service_api

import (
	"context"

	models "github.com/fortaber/Navigation-system/internal/pb/models"
	serv_models "github.com/fortaber/Navigation-system/internal/models"
	"github.com/fortaber/Navigation-system/internal/pb/route_api"
)

func (s *RouteServiceAPI) BuildRoute(ctx context.Context, req *route_api.BuildRouteRequest) (*route_api.BuildRouteResponse, error) {
	route, err := s.routeService.BuildRoute(ctx, req.StartPoint, req.EndPoint)
	if err != nil {
		return &route_api.BuildRouteResponse{}, err
	}
	return &route_api.BuildRouteResponse{
		Route: &models.RouteModel{
				Key: route.Key,
				Length: uint64(route.Length),
				Points: convertPoints(route.Points),
			},
	}, nil
}

func convertPoints(points []serv_models.Point) []*models.PointsModel {
	result := make([]*models.PointsModel, 0, len(points))
	for _, point := range points {
		result = append(result, &models.PointsModel{
			Id:   point.ID,
			Name: point.Name,
			Type: point.Type,
			Lati: point.Lati,
			Long: point.Long,
		})
	}
	return result
}
