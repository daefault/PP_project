package bootstrap

import (
    "github.com/daefault/PP_Project/config"
    "github.com/daefault/PP_Project/internal/storage/gameStorage"
)

func InitGameStorage(cfg *config.Config) (*gameStorage.GameStorage, error) {
    return gameStorage.NewGameStorage(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.DB)
}