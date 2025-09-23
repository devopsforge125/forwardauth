package logging

import (
    "net/http"
    "net/http/httptest"
    "testing"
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

