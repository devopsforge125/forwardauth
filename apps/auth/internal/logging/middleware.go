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
    header http.Header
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
            rec := &ResponseRecorder{ResponseWriter: c.Response().Writer, header: http.Header{}}
            c.Response().Writer = rec
            start := time.Now()
            err := next(c)
            latency := time.Since(start)

            host, _, _ := net.SplitHostPort(req.RemoteAddr)
            if host == "" {
                host = req.RemoteAddr
            }

            // Structured log via slog
            slogger := L
            fields := []any{
                "ts", time.Now().UTC().Format(time.RFC3339Nano),
                "component", "auth-http",
                "method", req.Method,
                "url", req.URL.String(),
                "path", req.URL.Path,
                "query", req.URL.RawQuery,
                "status", rec.status,
                "size", rec.size,
                "latency_ms", latency.Milliseconds(),
                "remote_ip", host,
                "user_agent", req.UserAgent(),
                "request_headers", CopyHeaders(req.Header),
                "response_headers", CopyHeaders(c.Response().Header()),
            }
            slogger.Info("request", fields...)

            // Echo already wrote headers; nothing else to do
            return err
        }
    }
}

// CopyHeaders returns a safe subset of headers for echoing back.
func CopyHeaders(h http.Header) map[string]string {
    out := make(map[string]string, len(h))
    for k, v := range h {
        // avoid propagating sensitive headers
        lk := strings.ToLower(k)
        if lk == "authorization" || lk == "cookie" || lk == "set-cookie" {
            continue
        }
        out[k] = strings.Join(v, ",")
    }
    return out
}
