package main

import (
    "net/http"
    "os"
    "time"

    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
)

func main() {
    e := echo.New()
    e.HideBanner = true
    e.HidePort = true
    e.Use(middleware.Recover())
    e.Use(middleware.Logger())

    e.GET("/healthz", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
    e.Any("/*", func(c echo.Context) error {
        req := c.Request()
        res := c.Response()
        now := time.Now().UTC().Format(time.RFC3339Nano)
        details := map[string]any{
            "datetime": now,
            "method": req.Method,
            "url": req.URL.String(),
            "path": req.URL.Path,
            "query": req.URL.RawQuery,
            "remote_addr": req.RemoteAddr,
            "request_headers": req.Header,
            "response_headers": res.Header(),
            "status": http.StatusOK,
        }
        return c.JSON(http.StatusOK, details)
    })

    addr := ":8081"
    if v := os.Getenv("ADDR"); v != "" { addr = v }
    _ = e.Start(addr)
}

