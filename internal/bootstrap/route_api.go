package bootstrap

import (
	route_service_api "github.com/fortaber/Navigation-system/internal/api/route_service_api"
	"github.com/fortaber/Navigation-system/internal/services/route_service"
)

func InitRouteServiceAPI(routeService *route_service.RouteService) *route_service_api.RouteServiceAPI {
	return route_service_api.NewRouteServiceAPI(routeService)
}
