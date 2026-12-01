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
        panic(fmt.Sprintf("ошибка конфига, %v", err))
    }

    gameStorage, err := bootstrap.InitGameStorage(cfg)
	if err != nil {
        panic(fmt.Sprintf("ошибка %v", err))
    }
	gameProducer := bootstrap.InitGameProducer(cfg)
    gameService := bootstrap.InitGameService(gameStorage, gameProducer)
    gameApi := bootstrap.InitGameServiceAPI(cfg, gameService)

    bootstrap.AppRun(*gameApi)
}