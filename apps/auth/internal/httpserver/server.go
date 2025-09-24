package httpserver

import (
    "context"
    "net/http"
    "time"

    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"

    "github.com/alibo/envoy-forwardauth/apps/auth/internal/auth"
    logmw "github.com/alibo/envoy-forwardauth/apps/auth/internal/logging"
)

type Server struct {
    e            *echo.Echo
    AcceptToken  string
    DenyStatus   int
}

func New(acceptToken string, denyStatus int) *Server {
    e := echo.New()
    e.HideBanner = true
    e.HidePort = true
    e.Use(middleware.Recover())
    e.Use(logmw.Middleware())

    s := &Server{e: e, AcceptToken: acceptToken, DenyStatus: denyStatus}
    g := e.Group("/api/v1/auth/http")
    g.GET("/healthz", s.health)
    g.Any("/forward", s.forward)   // Support exact prefix
    g.Any("/forward/*", s.forward) // Catch-all for forward auth

    // gRPC health exposure for convenience (gRPC runs on separate port)
    e.GET("/api/v1/auth/grpc/healthz", s.health)
    return s
}

func (s *Server) health(c echo.Context) error {
    return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// forward implements HTTP external auth: 200 to allow, 401/403 to deny.
func (s *Server) forward(c echo.Context) error {
    d := auth.Decide(c.Request(), s.AcceptToken)
    now := time.Now().UTC().Format(time.RFC3339Nano)
    hdr := logmw.CopyHeaders(c.Request().Header)
    if d == auth.Allow {
        c.Response().Header().Set("x-authz", "allow")
        return c.JSON(http.StatusOK, map[string]any{
            "decision": "allow",
            "datetime": now,
            "request_headers": hdr,
            "path": c.Request().URL.Path,
            "query": c.Request().URL.RawQuery,
        })
    }
    c.Response().Header().Set("x-authz", "deny")
    status := http.StatusForbidden
    if s.DenyStatus == http.StatusUnauthorized {
        status = http.StatusUnauthorized
    }
    return c.JSON(status, map[string]any{
        "decision": "deny",
        "datetime": now,
        "request_headers": hdr,
        "path": c.Request().URL.Path,
        "query": c.Request().URL.RawQuery,
    })
}

func (s *Server) Start(addr string) error { return s.e.Start(addr) }
func (s *Server) Shutdown(ctx context.Context) error { return s.e.Shutdown(ctx) }
