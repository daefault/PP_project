package game_service_api

import (
    "context"
    "github.com/daefault/PP_Project/internal/pb/game_api"
    "github.com/daefault/PP_Project/internal/pb/models"
)

func (s *GameServiceAPI) CreateGame(ctx context.Context, req *game_api.CreateGameRequest) (*models.GameModel, error) {
    view, err := s.gameService.CreateGame(ctx, int(req.Width), int(req.Height), int(req.Mines), req.Player)
    if err != nil {
        return &models.GameModel{}, err
    }
    return mapGameView(view), nil
}