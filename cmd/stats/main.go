package main

import (
    "fmt"
    "os"
    "github.com/daefault/PP_Project/config"
    "github.com/daefault/PP_Project/internal/bootstrap"
)

func main() {
    cfg, err := config.LoadConfig(os.Getenv("configPath"))
    if err != nil {
        panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
    }
    statsStorage := bootstrap.InitStatsStorage(cfg)
    statsService := bootstrap.InitStatsService(statsStorage)
    playersStatsProcessor := bootstrap.InitPlayersStatsProcessor(statsService)
    gameFinishedConsumer := bootstrap.InitGameFinishedConsumer(cfg, playersStatsProcessor)
    statsApi := bootstrap.InitStatsServiceAPI(statsService)
    bootstrap.AppRunStats(*statsApi, gameFinishedConsumer)
}