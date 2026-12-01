package bootstrap

import (
    "fmt"
    "log"
    "github.com/daefault/PP_Project/config"
    "github.com/daefault/PP_Project/internal/storage/statsStorage"
)

func InitStatsStorage(cfg *config.Config) *statsStorage.StatsStorage {
    connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
        cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
    storage, err := statsStorage.NewStatsStorage(connectionString)
    if err != nil {
        log.Panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
    }
    return storage
}