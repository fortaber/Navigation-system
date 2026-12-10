package redis_storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	redis "github.com/redis/go-redis/v9"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (s *RedisStorage) GetRouteByKey(ctx context.Context, key string) (*models.Route, error) {
	key = fmt.Sprintf("%s:%s", routeColumnName, key)
	data, err := s.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var r models.Route
	if err := json.Unmarshal([]byte(data), &r); err != nil {
		return nil, err
	}
	return &r, err
}
