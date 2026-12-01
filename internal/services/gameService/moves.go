package gameService

import "context"
import "time"
import "github.com/daefault/PP_Project/internal/models"


func (game_service *GameService) OpenCell(ctx context.Context, game_id string, x, y int) (*GameView, error) {
	game, err := game_service.storage.Get(ctx, game_id)
	if err != nil {
		return nil, err
	}
	err = game.Open(x, y)
	if err != nil {
		return nil, err
	}
	err = game_service.storage.Save(ctx, game)
	if err != nil {
		return nil, err
	}
	if game.Status == StatusWon || game.Status == StatusLost {
        result := models.ResultLose
        if game.Status == StatusWon {
            result = models.ResultWin
        }
        event := models.GameFinish{
            Game_id: game.Id,
            Player: game.Player,
            Result: result,
            Moves: game.Moves,
            Duration: int(time.Since(game.Start).Seconds()),
            Width: game.Width,
            Height: game.Height,
            Mines: game.Mines,
        }
        if err := game_service.producer.Publish(ctx, event); err != nil {
            return nil, err
        }
    }
	return game.View(), nil
}

func (game_service *GameService) FlagCell(ctx context.Context, game_id string, x, y int) (*GameView, error) {
	game, err := game_service.storage.Get(ctx, game_id)
	if err != nil {
		return nil, err
	}
	err = game.Flag(x,y)
	if err != nil {
		return nil, err
	}
	err = game_service.storage.Save(ctx, game)
	if err != nil {
		return nil, err
	}
	return game.View(), nil
}