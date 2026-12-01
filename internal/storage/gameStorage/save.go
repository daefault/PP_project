package gameStorage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"github.com/daefault/PP_Project/internal/services/gameService"
)

const TTL = time.Hour

func (game_storage *GameStorage) Save(ctx context.Context, game *gameService.Game) error {
	data, err := json.Marshal(game)
	if err != nil {
		return fmt.Errorf("ошибка %w", err)
	}
	key := fmt.Sprintf("игра:%v", game.Id)
	err = game_storage.client.Set(ctx, key, data, TTL).Err()
	if err != nil {
		return fmt.Errorf("ошибка записи %w", err)
	}
	return nil
}
