package logging

import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/labstack/echo/v4"
)

func TestCopyHeaders(t *testing.T) {
    h := http.Header{}
    h.Set("X-Test", "a")
    h.Set("Authorization", "secret")
    h.Add("X-Test", "b")
    got := CopyHeaders(h)
    if _, ok := got["Authorization"]; ok {
        t.Fatalf("authorization should be filtered")
    }
    if got["X-Test"] != "a,b" {
        t.Fatalf("expected concatenated header, got %q", got["X-Test"])
    }
}

func TestResponseRecorder(t *testing.T) {
    rr := &ResponseRecorder{ResponseWriter: httptest.NewRecorder()}
    rr.WriteHeader(201)
    if rr.status != 201 { t.Fatalf("status not recorded") }
    rr.Write([]byte("ok"))
    if rr.size != 2 { t.Fatalf("size not tracked") }
}

func TestMiddleware_EndToEnd(t *testing.T) {
    e := echo.New()
    e.Use(Middleware())
    e.GET("/x", func(c echo.Context) error {
        c.Response().Header().Set("X-Resp", "yes")
        return c.String(201, "ok")
    })
    req := httptest.NewRequest(http.MethodGet, "/x?foo=1", nil)
    req.Header.Set("Authorization", "Bearer secret")
    req.Header.Set("X-Test", "a")
    req.RemoteAddr = "127.0.0.1"
    rec := httptest.NewRecorder()
    e.ServeHTTP(rec, req)
    if rec.Code != 201 { t.Fatalf("want 201 got %d", rec.Code) }
    if rec.Header().Get("X-Resp") != "yes" { t.Fatalf("missing response header") }
}

func TestResponseRecorder_DefaultStatus(t *testing.T) {
    rr := &ResponseRecorder{ResponseWriter: httptest.NewRecorder()}
    rr.Write([]byte("ok"))
    if rr.status != 200 { t.Fatalf("default status not 200, got %d", rr.status) }
}
