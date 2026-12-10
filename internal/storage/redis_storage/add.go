package redis_storage

import (
	"context"
	"fmt"
	"time"
	"encoding/json"

	"github.com/fortaber/Navigation-system/internal/models"
)

func (s *RedisStorage) UpsertRoute(ctx context.Context, route *models.Route) error {
	data, err := json.Marshal(route)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%s:%s", routeColumnName, route.Key)

	err = s.rdb.Set(ctx, key, data, time.Hour).Err()
	return err
}
