package bootstrap

import (
    "context"
    "fmt"
    server "github.com/daefault/PP_Project/internal/api/game_service_api"
    "github.com/daefault/PP_Project/internal/pb/game_api"
    httpSwagger "github.com/swaggo/http-swagger"
    "github.com/daefault/PP_Project/internal/ui"
    "github.com/go-chi/chi/v5"
    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "log/slog"
    "net"
    "net/http"
    "os"
)

func AppRun(api server.GameServiceAPI) {
    go func() {
        if err := runGRPCServer(api); err != nil {
            panic(fmt.Errorf("failed to run gRPC server: %v", err))
        }
    }()
    if err := runGatewayServer(); err != nil {
        panic(fmt.Errorf("failed to run gateway server: %v", err))
    }
}

func runGRPCServer(api server.GameServiceAPI) error {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        return err
    }
    s := grpc.NewServer()
    game_api.RegisterGameServiceServer(s, &api)
    slog.Info("gRPC-server server listening on :50051")
    return s.Serve(lis)
}

func runGatewayServer() error {
    ctx := context.Background()
    swaggerPath := os.Getenv("swaggerPath")
    r := chi.NewRouter()
    mux := runtime.NewServeMux()
    opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
    err := game_api.RegisterGameServiceHandlerFromEndpoint(ctx, mux, ":50051", opts)
    if err != nil {
        panic(err)
    }
    r.Get("/", func(w http.ResponseWriter, r *http.Request) {
        http.Redirect(w, r, "/ui/", http.StatusMovedPermanently)
    })
    r.Get("/ui", func(w http.ResponseWriter, r *http.Request) {
        http.Redirect(w, r, "/ui/", http.StatusMovedPermanently)
    })
    r.Handle("/ui/*", ui.Handler())
    r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
        http.ServeFile(w, r, swaggerPath)
    })
    r.Get("/docs/*", httpSwagger.Handler(
        httpSwagger.URL("/swagger.json"),
    ))
    r.Mount("/", mux)
    slog.Info("gRPC-Gateway server listening on :8080")
    return http.ListenAndServe(":8080", r)
}