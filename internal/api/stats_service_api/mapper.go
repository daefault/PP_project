package stats_service_api

import (
    "github.com/daefault/PP_Project/internal/models"
    proto_models "github.com/daefault/PP_Project/internal/pb/models"
)

func mapPlayerStats(stats *models.PlayerStats) *proto_models.PlayerStatsModel {
    return &proto_models.PlayerStatsModel{
        Player:  stats.Player,
        Games: int32(stats.Games),
        Won:    int32(stats.Won),
        Lost:   int32(stats.Lost),
    }
}