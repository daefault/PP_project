package bootstrap

import (
    service "github.com/daefault/PP_Project/internal/services/gameService"
    "github.com/daefault/PP_Project/internal/storage/gameStorage"
    "github.com/daefault/PP_Project/internal/producer/gameProducer"
)

func InitGameService(storage *gameStorage.GameStorage, producer *gameProducer.GameProducer) *service.GameService {
    return service.NewGameService(storage, producer)
}