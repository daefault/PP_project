package statsService

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

func (s *StatsService) Handle(ctx context.Context, event *models.GameFinish) error {
    return s.storage.AddFinishedGame(ctx, event)
}