package route_service_api

import (
	"github.com/fortaber/Navigation-system/internal/pb/route_api"
	"github.com/fortaber/Navigation-system/internal/services/route_service"
)

type RouteServiceAPI struct {
	route_api.UnimplementedRouteServiceServer
	routeService *route_service.RouteService
}

func NewRouteServiceAPI(routeService *route_service.RouteService) *RouteServiceAPI {
	return &RouteServiceAPI{
		routeService: routeService,
	}
}
