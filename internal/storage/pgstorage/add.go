package pgstorage

// Done
import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

func (storage *PGstorage) UpsertPoints(ctx context.Context, points []*models.Point) error {
	query := storage.upsertQuery(points)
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

func (storage *PGstorage) upsertQuery(points []*models.Point) squirrel.Sqlizer {
	pnts_infos := lo.Map(points, func(point *models.Point, _ int) *Point {
		return &Point{
			Name: point.Name,
			Type: point.Type,
			Lati: point.Lati,
			Long: point.Long,
		}
	})

	q := squirrel.Insert(tableName).Columns(NameСolumnName, TypeСolumnName, LongtudeСolumnName, LatitudeСolumnName).
		PlaceholderFormat(squirrel.Dollar)
	for _, info := range pnts_infos {
		q = q.Values(info.Name, info.Type, info.Long, info.Lati)
	}
	return q
}
