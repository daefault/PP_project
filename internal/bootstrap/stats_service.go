package bootstrap

import (
    "github.com/daefault/PP_Project/internal/services/statsService"
    "github.com/daefault/PP_Project/internal/storage/statsStorage"
)

func InitStatsService(statsStorage *statsStorage.StatsStorage) *statsService.StatsService {
    return statsService.NewStatsService(statsStorage)
}