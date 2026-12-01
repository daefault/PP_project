package gameService

import (
    "context"
    "github.com/daefault/PP_Project/internal/models"
)

type GameEventProducer interface {
    Publish(ctx context.Context, event models.GameFinish) error
}