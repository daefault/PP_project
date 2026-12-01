package gameStorage

import (
	"context"
	"errors"
	"fmt"
    "github.com/redis/go-redis/v9"
)

var GameNotFound = errors.New("игра не найдена")

type GameStorage struct {
	client *redis.Client
}

func NewGameStorage(host string, port int, db int) (*GameStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%v:%v", host, port),
		DB: db,
	})
	err := client.Ping(context.Background()).Err()
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения redis %w", err)
	}
	return &GameStorage{client: client}, nil
}