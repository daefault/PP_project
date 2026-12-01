package statsService

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

type storage interface {
    AddFinishedGame(ctx context.Context, event *models.GameFinish) error
    GetPlayerStats(ctx context.Context, player string) (*models.PlayerStats, error)
}

type StatsService struct {
    storage storage
}

func NewStatsService(storage storage) *StatsService {
    return &StatsService{
        storage: storage,
    }
}

func (s *StatsService) AddFinishedGame(ctx context.Context, event *models.GameFinish) error {
    return s.storage.AddFinishedGame(ctx, event)
}
