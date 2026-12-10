package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

func (storage *PGstorage) UpsertPoints(ctx context.Context, points []*models.Point) error {
	query := storage.upsertQueryPoints(points)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}
	_, err = storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		err = errors.Wrap(err, "exeс query")
	}
	return err
}

func (storage *PGstorage) UpsertRoads(ctx context.Context, roads []*models.Road) error {
	query := storage.upsertQueryRoads(roads)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}
	_, err = storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		err = errors.Wrap(err, "exeс query")
	}
	return err
}

func (storage *PGstorage) upsertQueryPoints(pointModels []*models.Point) squirrel.Sqlizer {
	pnts_infos := lo.Map(pointModels, func(point *models.Point, _ int) *Point {
		return &Point{
			Name: point.Name,
			Type: point.Type,
			Lati: point.Lati,
			Long: point.Long,
		}
	})

	q := squirrel.Insert(points.tableName).Columns(points.nameColumnName, points.typeColumnName, points.longitudeColumnName, points.latitudeColumnName).
		PlaceholderFormat(squirrel.Dollar)
	for _, info := range pnts_infos {
		q = q.Values(info.Name, info.Type, info.Long, info.Lati)
	}
	return q
}

func (storage *PGstorage) upsertQueryRoads(roadsModels []*models.Road) squirrel.Sqlizer {
	pnts_infos := lo.Map(roadsModels, func(road *models.Road, _ int) *Road {
		return &Road{
			Length:     road.Length,
			PointStart: road.PointStart,
			PointEnd:   road.PointEnd,
		}
	})

	q := squirrel.Insert(roads.tableName).Columns(roads.lengthColumnName, roads.pointStartColumnName, roads.pointEndColumnName).
		PlaceholderFormat(squirrel.Dollar)
	for _, info := range pnts_infos {
		q = q.Values(info.Length, info.PointStart, info.PointEnd)
	}
	return q
}
