package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorge(connString string) (*PGstorage, error) {

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	storage := &PGstorage{
		db: db,
	}
	err = storage.initTablePoints()
	if err != nil {
		return nil, err
	}
	err = storage.initTableRoads()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *PGstorage) initTablePoints() error {
	sql := fmt.Sprintf(`
    CREATE TABLE IF NOT EXISTS %v (
        %v SERIAL PRIMARY KEY,
        %v VARCHAR(100) NOT NULL,
        %v VARCHAR(255) NOT NULL,
        %v FLOAT(30) NOT NULL,
		%v FLOAT(30) NOT NULL
    )`, points.tableName, points.idColumnName, points.nameColumnName, points.typeColumnName, points.latitudeColumnName, points.longitudeColumnName)
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "initition table points")
	}
	return nil
}

func (s *PGstorage) initTableRoads() error {
	sql := fmt.Sprintf(`
    CREATE TABLE IF NOT EXISTS %v (
        %v SERIAL PRIMARY KEY,
        %v FLOAT(30) NOT NULL,
        %v INTEGER NOT NULL,
        %v INTEGER NOT NULL
    )`, roads.tableName, roads.idColumnName, roads.lengthColumnName, roads.pointStartColumnName, roads.pointEndColumnName)
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "initition table roads")
	}
	return nil
}
