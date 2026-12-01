package playersstatsprocessor

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

type statsService interface {
    AddFinishedGame(ctx context.Context, event *models.GameFinish) error
}

type PlayersStatsProcessor struct {
    statsService statsService
}

func NewPlayersStatsProcessor(statsService statsService) *PlayersStatsProcessor {
    return &PlayersStatsProcessor{
        statsService: statsService,
    }
}