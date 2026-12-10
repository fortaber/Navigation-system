package redis_storage

import (
	// "fmt"

	redis "github.com/redis/go-redis/v9"
	"github.com/pkg/errors"
)

type RedisStorage struct {
	rdb *redis.Client
}

func NewRedisStorage(connString string) (*RedisStorage, error) {

	config, err := redis.ParseURL(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	rdb := redis.NewClient(config)

	storage := &RedisStorage{
		rdb: rdb,
	}

	return storage, nil
}
