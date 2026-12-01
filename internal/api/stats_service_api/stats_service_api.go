package stats_service_api

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
    "github.com/daefault/PP_Project/internal/pb/stats_api"
)

type statsService interface {
    GetPlayerStats(ctx context.Context, player string) (*models.PlayerStats, error)
}

type StatsServiceAPI struct {
    stats_api.UnimplementedStatsServiceServer
    statsService statsService
}

func NewStatsServiceAPI(statsService statsService) *StatsServiceAPI {
    return &StatsServiceAPI{
        statsService: statsService,
    }
}