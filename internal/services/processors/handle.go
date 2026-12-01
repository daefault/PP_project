package playersstatsprocessor

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

func (p *PlayersStatsProcessor) Handle(ctx context.Context, event *models.GameFinish) error {
    return p.statsService.AddFinishedGame(ctx, event)
}