package pgstorage

// Done
import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/pkg/errors"
)

func (storage *PGstorage) GetPointsByIDs(ctx context.Context, IDs []uint64) ([]*models.Point, error) {
	query := storage.getQuery(IDs)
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

func (storage *PGstorage) getQuery(IDs []uint64) squirrel.Sqlizer {
	q := squirrel.Select(IDСolumnName, NameСolumnName, TypeСolumnName, LongtudeСolumnName, LatitudeСolumnName).From(tableName).
		Where(squirrel.Eq{IDСolumnName: IDs}).PlaceholderFormat(squirrel.Dollar)
	return q
}
