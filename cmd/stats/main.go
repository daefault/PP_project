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
    gameFinishedConsumer := bootstrap.InitGameFinishedConsumer(cfg, statsService)
    statsApi := bootstrap.InitStatsServiceAPI(statsService)

    bootstrap.AppRunStats(*statsApi, gameFinishedConsumer)
}