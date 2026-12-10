package bootstrap

import (
	"fmt"
	"log"
	"net"
	"net/url"

	"github.com/fortaber/Navigation-system/config"
	"github.com/fortaber/Navigation-system/internal/storage/redis_storage"
)

func InitRedisStorage(cfg *config.Config) *redis_storage.RedisStorage {
	redisURL := &url.URL{
		Scheme: "redis",
		Host:   net.JoinHostPort(cfg.Redis.Host, cfg.Redis.Port),
		Path:   fmt.Sprintf("/%d", cfg.Redis.Database_number),
	}
	if cfg.Redis.Password != "" {
		redisURL.User = url.UserPassword(cfg.Redis.Username, cfg.Redis.Password)
	}
	connectionString := redisURL.String()
	storage, err := redis_storage.NewRedisStorage(connectionString)
	if err != nil {
		log.Panicf("ошибка инициализации БД, %v", err)
		panic(err)
	}
	return storage
}
