package main

import (
    "context"
    "log"
    "net"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/alibo/envoy-forwardauth/apps/auth/internal/config"
    "github.com/alibo/envoy-forwardauth/apps/auth/internal/grpcserver"
    "github.com/alibo/envoy-forwardauth/apps/auth/internal/httpserver"
    logx "github.com/alibo/envoy-forwardauth/apps/auth/internal/logging"
)

var (
    version = "dev"
    commit  = ""
)

func main() {
    cfg := config.New()
    logx.Init(cfg.LogJSON)

    // Start HTTP server
    httpSrv := httpserver.New(cfg.AcceptToken, cfg.DenyStatus)
    go func() {
        if err := httpSrv.Start(cfg.HTTPAddr); err != nil {
            log.Fatalf("http server error: %v", err)
        }
    }()

    // Start gRPC server
    grpcSrv := grpcserver.New(cfg.AcceptToken, cfg.DenyStatus)
    ln, err := net.Listen("tcp", cfg.GRPCAddr)
    if err != nil {
        log.Fatalf("grpc listen error: %v", err)
    }
    go func() {
        if err := grpcSrv.Serve(ln); err != nil {
            log.Fatalf("grpc server error: %v", err)
        }
    }()

    log.Printf("forwardauth started version=%s commit=%s http=%s grpc=%s", version, commit, cfg.HTTPAddr, cfg.GRPCAddr)

    // Wait for termination
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()
    <-ctx.Done()
    // Graceful shutdown with timeout
    sdCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    grpcSrv.Stop()
    _ = httpSrv.Shutdown(sdCtx)
    os.Exit(0)
}
