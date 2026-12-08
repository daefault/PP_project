package bootstrap

import (
    "context"
    "fmt"
    server "github.com/daefault/PP_Project/internal/api/stats_service_api"
    gamefinishedconsumer "github.com/daefault/PP_Project/internal/consumer/gameFinishedConsumer"
    "github.com/daefault/PP_Project/internal/pb/stats_api"
    httpSwagger "github.com/swaggo/http-swagger"
    "github.com/go-chi/chi/v5"
    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "log/slog"
    "net"
    "net/http"
    "os"
)

func AppRunStats(api server.StatsServiceAPI, gameFinishedConsumer *gamefinishedconsumer.GameFinishedConsumer) {
    go gameFinishedConsumer.Consume(context.Background())
    go func() {
        if err := runStatsGRPCServer(api); err != nil {
            panic(fmt.Errorf("failed to run gRPC server: %v", err))
        }
    }()
    if err := runStatsGatewayServer(); err != nil {
        panic(fmt.Errorf("failed to run gateway server: %v", err))
    }
}

func runStatsGRPCServer(api server.StatsServiceAPI) error {
    lis, err := net.Listen("tcp", ":50052")
    if err != nil {
        return err
    }
    s := grpc.NewServer()
    stats_api.RegisterStatsServiceServer(s, &api)
    slog.Info("stats gRPC-server listening on :50052")
    return s.Serve(lis)
}

func runStatsGatewayServer() error {
    ctx := context.Background()
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()
    swaggerPath := os.Getenv("swaggerPath")
    mux := runtime.NewServeMux()
    opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
    err := stats_api.RegisterStatsServiceHandlerFromEndpoint(ctx, mux, ":50052", opts)
    if err != nil {
        panic(err)
    }
    r := chi.NewRouter()
    r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
        http.ServeFile(w, r, swaggerPath)
    })
    r.Get("/docs/*", httpSwagger.Handler(
        httpSwagger.URL("/swagger.json"),
    ))
    r.Mount("/", mux)
    slog.Info("stats gRPC-Gateway listening on :8082")
    return http.ListenAndServe(":8082", r)
}