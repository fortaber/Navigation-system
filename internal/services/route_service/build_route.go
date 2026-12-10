package route_service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (s *RouteService) BuildRoute(ctx context.Context, startPoint uint64, endPoint uint64) (*models.Route, error) {
	key := fmt.Sprintf("%d:%d", startPoint, endPoint)
	route, err := s.routeStorage.GetRouteByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	// если есть в кэше
	if route != nil {
		slog.Info(fmt.Sprintf("Found route %s in cash", key))
		return route, nil
	}
	// если нет, создать маршрут и добавить
	route = &models.Route{ // !!!!!!!!!!!!!!!!!!!!!!!!! Заменить на запрос по api к 1 сервису
		Key: key,
		Length: float64(startPoint)+float64(endPoint),
		Points: []models.Point{{
				ID: startPoint,
				Name: "test point 1",
				Type: "test type",
				Long: 1.2,
				Lati: 3.4,
			}, {
				ID: endPoint,
				Name: "test point 2",
				Type: "test type",
				Long: 5.6,
				Lati: 7.8,
			}},
	}
	err = s.routeStorage.UpsertRoute(ctx, route)
	if err != nil {
		return nil, err
	}
	slog.Info(fmt.Sprintf("Added route %s in cash", key))
	return route, nil
}
