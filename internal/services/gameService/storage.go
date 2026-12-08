package gameService

import "context"

type GameStorage interface {
    Save(ctx context.Context, game *Game) error
    Get(ctx context.Context, id string) (*Game, error)
}