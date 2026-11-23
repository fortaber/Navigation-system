package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/fortaber/Navigation-system/internal/models"
	"github.com/pkg/errors"
	// "github.com/samber/lo"
)

func (storage *PGstorage) UpsertPointInfo(ctx context.Context, pointInfos []*models.Point) error {
	query := storage.upsertQuery(pointInfos)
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
	// infos := lo.Map(studentInfos, func(info *models.StudentInfo, _ int) *StudentInfo {
	// 	return &StudentInfo{
	// 		Name:  info.Name,
	// 		Email: info.Email,
	// 		Age:   info.Age,
	// 	}
	// })

	q := squirrel.Insert(tableName).Columns(NameСolumnName, TypeСolumnName, LongitudeСolumnName, LatitudeСolumnName).
		PlaceholderFormat(squirrel.Dollar)
	for _, point := range points {
		q = q.Values(point.Name, point.Type, point.Longitude, point.Latitude)
	}
	return q
}
