package gamefinishedconsumer

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

type playersStatsProcessor interface {
    Handle(ctx context.Context, event *models.GameFinish) error
}

type GameFinishedConsumer struct {
    playersStatsProcessor playersStatsProcessor
    kafkaBroker           []string
    topicName             string
}

func NewGameFinishedConsumer(playersStatsProcessor playersStatsProcessor, kafkaBroker []string, topicName string) *GameFinishedConsumer {
    return &GameFinishedConsumer{
        playersStatsProcessor: playersStatsProcessor,
        kafkaBroker:           kafkaBroker,
        topicName:             topicName,
    }
}