package game_service_api

import (
    "context"
    "github.com/daefault/PP_Project/internal/pb/game_api"
    "github.com/daefault/PP_Project/internal/pb/models"
)

func (s *GameServiceAPI) GetGame(ctx context.Context, req *game_api.GetGameRequest) (*models.GameModel, error) {
    view, err := s.gameService.GetGame(ctx, req.GameId)
    if err != nil {
        return &models.GameModel{}, err
    }
    return mapGameView(view), nil
}