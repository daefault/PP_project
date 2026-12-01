package bootstrap

import (
    server "github.com/daefault/PP_Project/internal/api/stats_service_api"
    "github.com/daefault/PP_Project/internal/services/statsService"
)

func InitStatsServiceAPI(statsService *statsService.StatsService) *server.StatsServiceAPI {
    return server.NewStatsServiceAPI(statsService)
}