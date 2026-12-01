package gameService

type GameService struct {
    storage GameStorage
    producer GameEventProducer
}

func NewGameService(storage GameStorage, producer GameEventProducer) *GameService {
    return &GameService{storage: storage, producer: producer}
}