package bootstrap

import (
    "fmt"
    "github.com/daefault/PP_Project/config"
    gamefinishedconsumer "github.com/daefault/PP_Project/internal/consumer/gameFinishedConsumer"
    playersstatsprocessor "github.com/daefault/PP_Project/internal/services/processors"
)

func InitGameFinishedConsumer(cfg *config.Config, playersStatsProcessor *playersstatsprocessor.PlayersStatsProcessor) *gamefinishedconsumer.GameFinishedConsumer {
    kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
    return gamefinishedconsumer.NewGameFinishedConsumer(playersStatsProcessor, kafkaBrokers, cfg.Kafka.GameFinishedTopic)
}