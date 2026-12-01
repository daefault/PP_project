package game_service_api

import (
    "context"
    "github.com/daefault/PP_Project/internal/pb/game_api"
    "github.com/daefault/PP_Project/internal/pb/models"
)

func (s *GameServiceAPI) FlagCell(ctx context.Context, req *game_api.FlagCellRequest) (*models.GameModel, error) {
    view, err := s.gameService.FlagCell(ctx, req.GameId, int(req.X), int(req.Y))
    if err != nil {
        return &models.GameModel{}, err
    }
    return mapGameView(view), nil
}