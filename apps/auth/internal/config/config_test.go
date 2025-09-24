package config

import (
    "os"
    "testing"
)

func TestAddrNormalize(t *testing.T) {
    if got := addr(":8080"); got != ":8080" { t.Fatalf("want :8080 got %s", got) }
    if got := addr("8080"); got != ":8080" { t.Fatalf("want :8080 got %s", got) }
    if got := addr("127.0.0.1:8080"); got != "127.0.0.1:8080" { t.Fatalf("host port not preserved") }
}

func TestNew_FromEnv(t *testing.T) {
    t.Setenv("HTTP_ADDR", "8085")
    t.Setenv("GRPC_ADDR", ":9095")
    t.Setenv("AUTH_ACCEPT_TOKEN", "token123")
    t.Setenv("LOG_JSON", "1")
    t.Setenv("AUTH_DENY_STATUS", "401")
    cfg := New()
    if cfg.HTTPAddr != ":8085" { t.Fatalf("HTTPAddr = %q", cfg.HTTPAddr) }
    if cfg.GRPCAddr != ":9095" { t.Fatalf("GRPCAddr = %q", cfg.GRPCAddr) }
    if cfg.AcceptToken != "token123" { t.Fatalf("AcceptToken = %q", cfg.AcceptToken) }
    if !cfg.LogJSON { t.Fatalf("LogJSON expected true") }
    if cfg.DenyStatus != 401 { t.Fatalf("DenyStatus = %d", cfg.DenyStatus) }
    // unset ensures defaults
    os.Unsetenv("HTTP_ADDR"); os.Unsetenv("GRPC_ADDR"); os.Unsetenv("AUTH_ACCEPT_TOKEN"); os.Unsetenv("LOG_JSON"); os.Unsetenv("AUTH_DENY_STATUS")
}

func TestParseBool(t *testing.T) {
    if parseBool("") { t.Fatalf("empty should be false") }
    if parseBool("0") { t.Fatalf("0 should be false") }
    if parseBool("false") { t.Fatalf("false should be false") }
    if !parseBool("1") { t.Fatalf("1 should be true") }
    if !parseBool("true") { t.Fatalf("true should be true") }
}

func TestNew_Defaults(t *testing.T) {
    t.Setenv("HTTP_ADDR", "")
    t.Setenv("GRPC_ADDR", "")
    t.Setenv("AUTH_ACCEPT_TOKEN", "")
    t.Setenv("LOG_JSON", "")
    t.Setenv("AUTH_DENY_STATUS", "")
    cfg := New()
    if cfg.HTTPAddr == "" || cfg.GRPCAddr == "" { t.Fatalf("addrs not set: %v", cfg) }
    if cfg.AcceptToken == "" { t.Fatalf("default token empty") }
    // Default JSON true
    if !cfg.LogJSON { t.Fatalf("LogJSON default should be true") }
    if cfg.DenyStatus != 403 { t.Fatalf("DenyStatus default should be 403, got %d", cfg.DenyStatus) }
}
