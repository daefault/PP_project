package statsService

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

func (s *StatsService) GetPlayerStats(ctx context.Context, player string) (*models.PlayerStats, error) {
    return s.storage.GetPlayerStats(ctx, player)
}