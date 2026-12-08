package statsService

import (
    "context"

    "github.com/daefault/PP_Project/internal/models"
)

func (s *StatsService) GetPlayerStats(ctx context.Context, player string) (*models.PlayerStats, error) {
    results, err := s.storage.GetGameResultsByPlayer(ctx, player)
    if err != nil {
        return nil, err
    }

    stats := &models.PlayerStats{Player: player}
    for _, result := range results {
        stats.Games++
        if result.Result == models.ResultWin {
            stats.Won++
        } else {
            stats.Lost++
        }
    }
    return stats, nil
}