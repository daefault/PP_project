package gameStorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/daefault/PP_Project/internal/services/gameService"
    "github.com/redis/go-redis/v9"
)

func (game_storage *GameStorage) Get(ctx context.Context, id string) (*gameService.Game, error) {
	key := fmt.Sprintf("игра:%v", id)
	data, err := game_storage.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, GameNotFound
		}
		return nil, fmt.Errorf("ошибка чтения %w", err)
	}
	var game gameService.Game
	err = json.Unmarshal([]byte(data), &game)
	if err != nil {
		return nil, fmt.Errorf("ошибка %w", err)
	}
	return &game, nil
}