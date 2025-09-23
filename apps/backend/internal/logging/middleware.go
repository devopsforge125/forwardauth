package logging

import (
    "net"
    "net/http"
    "strings"
    "time"

    "github.com/labstack/echo/v4"
)

type ResponseRecorder struct {
    http.ResponseWriter
    status int
    size   int
}

func (r *ResponseRecorder) WriteHeader(code int) {
    r.status = code
    r.ResponseWriter.WriteHeader(code)
}

func (r *ResponseRecorder) Write(b []byte) (int, error) {
    if r.status == 0 {
        r.status = 200
    }
    n, err := r.ResponseWriter.Write(b)
    r.size += n
    return n, err
}

func Middleware() echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            req := c.Request()
            rec := &ResponseRecorder{ResponseWriter: c.Response().Writer}
            c.Response().Writer = rec
            start := time.Now()
            err := next(c)

            host, _, _ := net.SplitHostPort(req.RemoteAddr)
            if host == "" { host = req.RemoteAddr }

            L.Info("request", 
                "ts", time.Now().UTC().Format(time.RFC3339Nano),
                "component", "backend",
                "method", req.Method,
                "url", req.URL.String(),
                "path", req.URL.Path,
                "query", req.URL.RawQuery,
                "status", rec.status,
                "size", rec.size,
                "latency_ms", time.Since(start).Milliseconds(),
                "remote_ip", host,
                "user_agent", req.UserAgent(),
                "request_headers", copyHeaders(req.Header),
                "response_headers", copyHeaders(c.Response().Header()),
            )
            return err
        }
    }
}

func copyHeaders(h http.Header) map[string]string {
    out := make(map[string]string, len(h))
    for k, v := range h {
        lk := strings.ToLower(k)
        if lk == "authorization" || lk == "cookie" || lk == "set-cookie" { continue }
        out[k] = strings.Join(v, ",")
    }
    return out
}

