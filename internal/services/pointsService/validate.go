package pointsService

import (
	"errors"
	"fmt"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (s *PointsService) validatePoints(points []*models.Point) error {
	for _, point := range points {
		if len(point.Name) >= 100 {
			return errors.New("Название точки не должно превышать 100 символов")
		}
		if len(point.Type) >= 255 {
			return errors.New("Тип точки не должен превышать 255 символов")
		}
		if point.Lati < -90 || point.Lati > 90 {
			return fmt.Errorf("Некорректная широта точки %v", point.Lati)
		}
		if point.Long < -180 || point.Long > 180 {
			return fmt.Errorf("Некорректная долгота точки %v", point.Long)
		}
	}
	return nil
}

func (s *PointsService) validateRoads(roads []*models.Road) error {
	for _, road := range roads {
		if road.Length <= 0 {
			return errors.New("Длина дороги должна быть больше 0")
		}
	}
	return nil
}
