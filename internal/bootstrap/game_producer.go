package bootstrap

import (
    "github.com/daefault/PP_Project/config"
    "github.com/daefault/PP_Project/internal/producer/gameProducer"
)

func InitGameProducer(cfg *config.Config) *gameProducer.GameProducer {
    return gameProducer.NewGameProducer(cfg.Kafka.Host, cfg.Kafka.Port, cfg.Kafka.GameFinishedTopic)
}