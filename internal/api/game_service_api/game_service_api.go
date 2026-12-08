package game_service_api

import (
    "context"
    "github.com/daefault/PP_Project/internal/pb/game_api"
    service "github.com/daefault/PP_Project/internal/services/gameService"
    "github.com/daefault/PP_Project/internal/pb/stats_api"
)

type gameService interface {
    CreateGame(ctx context.Context, width, height, mines int, player string) (*service.GameView, error)
    GetGame(ctx context.Context, game_id string) (*service.GameView, error)
    OpenCell(ctx context.Context, game_id string, x, y int) (*service.GameView, error)
    FlagCell(ctx context.Context, game_id string, x, y int) (*service.GameView, error)
}

type GameServiceAPI struct {
    game_api.UnimplementedGameServiceServer
    gameService gameService
    statsClient stats_api.StatsServiceClient
}

func NewGameServiceAPI(gameService gameService, statsClient stats_api.StatsServiceClient) *GameServiceAPI {
    return &GameServiceAPI{
        gameService: gameService,
        statsClient: statsClient,
    }
}