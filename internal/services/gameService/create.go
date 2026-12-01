package gameService

import (
	"context"
	"math/rand"
	"time"
)

func (game_service *GameService) CreateGame(ctx context.Context, width, height, mines int, name string) (*GameView, error) {
	game, err := NewGame(width, height, mines, rand.New(rand.NewSource(time.Now().UnixNano())))
	if err != nil {
		return nil, err
	}
	game.Player = name
	err = game_service.storage.Save(ctx, game)
	if err != nil {
		return nil, err
	}
	return game.View(), nil
}