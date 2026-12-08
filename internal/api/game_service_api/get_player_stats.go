package game_service_api

import (
    "context"
    game_api "github.com/daefault/PP_Project/internal/pb/game_api"
    "github.com/daefault/PP_Project/internal/pb/models"
    stats_api "github.com/daefault/PP_Project/internal/pb/stats_api"
)

func (s *GameServiceAPI) GetPlayerStats(ctx context.Context, req *game_api.GetPlayerStatsRequest) (*models.PlayerStatsModel, error) {
    stats, err := s.statsClient.GetPlayerStats(ctx, &stats_api.GetPlayerStatsRequest{Player: req.Player})
    if err != nil {
        return &models.PlayerStatsModel{}, err
    }
    return stats, nil
}