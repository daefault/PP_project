package statsService

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

type storage interface {
    SaveGameResult(ctx context.Context, event *models.GameFinish) error
    GetGameResultsByPlayer(ctx context.Context, player string) ([]*models.GameFinish, error)
}

type StatsService struct {
    storage storage
}

func NewStatsService(storage storage) *StatsService {
    return &StatsService{
        storage: storage,
    }
}

func (s *StatsService) Handle(ctx context.Context, event *models.GameFinish) error {
    return s.storage.SaveGameResult(ctx, event)
}