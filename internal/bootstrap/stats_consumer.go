package bootstrap

import (
    "fmt"
    "github.com/daefault/PP_Project/config"
    gamefinishedconsumer "github.com/daefault/PP_Project/internal/consumer/gameFinishedConsumer"
    "github.com/daefault/PP_Project/internal/services/statsService"
)

func InitGameFinishedConsumer(cfg *config.Config, statsService *statsService.StatsService) *gamefinishedconsumer.GameFinishedConsumer {
    kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
    return gamefinishedconsumer.NewGameFinishedConsumer(statsService, kafkaBrokers, cfg.Kafka.GameFinishedTopic)
}