package config

import (
    "net"
    "os"
)

type Config struct {
    HTTPAddr       string
    GRPCAddr       string
    AcceptToken    string
    LogJSON        bool
    DenyStatus     int
}

func getenv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

func New() Config {
    // Parse deny status; default 403, allow 401
    ds := 403
    if v := getenv("AUTH_DENY_STATUS", ""); v != "" {
        switch v {
        case "401":
            ds = 401
        case "403":
            ds = 403
        }
    }
    return Config{
        HTTPAddr:    addr(getenv("HTTP_ADDR", ":8080")),
        GRPCAddr:    addr(getenv("GRPC_ADDR", ":9090")),
        AcceptToken: getenv("AUTH_ACCEPT_TOKEN", "good"),
        LogJSON:     parseBool(getenv("LOG_JSON", "1")),
        DenyStatus:  ds,
    }
}

func parseBool(v string) bool {
    switch v {
    case "", "0", "false", "FALSE", "no", "No", "off":
        return false
    default:
        return true
    }
}

func addr(a string) string {
    // Normalize address to ":port" or "host:port"; allow plain port
    if _, _, err := net.SplitHostPort(a); err == nil {
        return a
    }
    if a != "" && a[0] == ':' {
        return a
    }
    return ":" + a
}
