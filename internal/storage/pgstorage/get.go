package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/pkg/errors"
)

func (storage *PGstorage) GetPointsByIDs(ctx context.Context, IDs []uint64) ([]*models.Point, error) {
	query := storage.getQueryPoints(IDs)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	var points []*models.Point
	for rows.Next() {
		var p models.Point
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Long, &p.Lati); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		points = append(points, &p)
	}
	return points, nil
}

func (storage *PGstorage) getQueryPoints(IDs []uint64) squirrel.Sqlizer {
	q := squirrel.Select(points.idColumnName, points.nameColumnName, points.typeColumnName, points.longitudeColumnName, points.latitudeColumnName).From(points.tableName).
		Where(squirrel.Eq{points.idColumnName: IDs}).PlaceholderFormat(squirrel.Dollar)
	return q
}

func (storage *PGstorage) GetPointWithRoadsByID(ctx context.Context, ID uint64) (*models.PointWithRoads, error) {
	query := storage.getQueryPointWithRoads(ID)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	defer rows.Close()

	var pointWithRoads *models.PointWithRoads
	for rows.Next() {
		if pointWithRoads == nil {
			pointWithRoads = &models.PointWithRoads{ConnectedRoads: make([]models.Road, 0)}
		}

		var roadID, pointStart, pointEnd *int32
		var roadLength *float64
		if err := rows.Scan(
			&pointWithRoads.ID,
			&pointWithRoads.Name,
			&pointWithRoads.Type,
			&pointWithRoads.Long,
			&pointWithRoads.Lati,
			&roadID,
			&roadLength,
			&pointStart,
			&pointEnd,
		); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}

		if roadID != nil {
			pointWithRoads.ConnectedRoads = append(pointWithRoads.ConnectedRoads,
				models.Road{
					ID:         uint64(*roadID),
					Length:     *roadLength,
					PointStart: uint64(*pointStart),
					PointEnd:   uint64(*pointEnd),
				},
			)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to read rows")
	}
	if pointWithRoads == nil {
		return nil, errors.Errorf("point with id %d not found", ID)
	}
	return pointWithRoads, nil
}

func (storage *PGstorage) getQueryPointWithRoads(ID uint64) squirrel.Sqlizer {
	q := squirrel.Select(
		"p."+points.idColumnName,
		"p."+points.nameColumnName,
		"p."+points.typeColumnName,
		"p."+points.longitudeColumnName,
		"p."+points.latitudeColumnName,
		"r."+roads.idColumnName,
		"r."+roads.lengthColumnName,
		"r."+roads.pointStartColumnName,
		"r."+roads.pointEndColumnName,
	).
		From(points.tableName + " p").
		LeftJoin(
			roads.tableName + " r ON r." + roads.pointStartColumnName + " = p." + points.idColumnName +
				" OR r." + roads.pointEndColumnName + " = p." + points.idColumnName,
		).
		Where(squirrel.Eq{"p." + points.idColumnName: ID}).
		PlaceholderFormat(squirrel.Dollar)
	return q
}
