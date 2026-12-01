package gameService

import "context"

func (game_service *GameService) GetGame(ctx context.Context, game_id string) (*GameView, error) {
	game, err := game_service.storage.Get(ctx, game_id)
	if err != nil{
		return nil, err
	}
	return game.View(), nil
}