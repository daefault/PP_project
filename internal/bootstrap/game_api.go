package bootstrap

import (
    "fmt"
    "log"
    "github.com/daefault/PP_Project/config"
    server "github.com/daefault/PP_Project/internal/api/game_service_api"
    "github.com/daefault/PP_Project/internal/pb/stats_api"
    "github.com/daefault/PP_Project/internal/services/gameService"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

func InitGameServiceAPI(cfg *config.Config, gameService *gameService.GameService) *server.GameServiceAPI {
    conn, err := grpc.NewClient(cfg.StatsService.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Panic(fmt.Sprintf("failed to create gRPC client for stats, %v", err))
    }
    statsClient := stats_api.NewStatsServiceClient(conn)
    return server.NewGameServiceAPI(gameService, statsClient)
}