package stats_service_api

import (
    "context"
    proto_models "github.com/daefault/PP_Project/internal/pb/models"
    "github.com/daefault/PP_Project/internal/pb/stats_api"
)

func (s *StatsServiceAPI) GetPlayerStats(ctx context.Context, req *stats_api.GetPlayerStatsRequest) (*proto_models.PlayerStatsModel, error) {
    stats, err := s.statsService.GetPlayerStats(ctx, req.PlayerName)
    if err != nil {
        return &proto_models.PlayerStatsModel{}, err
    }
    return mapPlayerStats(stats), nil
}