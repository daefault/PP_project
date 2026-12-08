package bootstrap

import (
    playersstatsprocessor "github.com/daefault/PP_Project/internal/services/processors"
    "github.com/daefault/PP_Project/internal/services/statsService"
)

func InitPlayersStatsProcessor(statsService *statsService.StatsService) *playersstatsprocessor.PlayersStatsProcessor {
    return playersstatsprocessor.NewPlayersStatsProcessor(statsService)
}