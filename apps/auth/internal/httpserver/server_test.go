package httpserver

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestForward_AllowAndDeny(t *testing.T) {
    s := New("good", http.StatusForbidden)

    // Allow by path
    req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/http/forward/allow?x=1", nil)
    rec := httptest.NewRecorder()
    s.e.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("want 200 got %d", rec.Code) }
    if rec.Header().Get("x-authz") != "allow" { t.Fatalf("missing allow header") }

    // Deny by query
    req2 := httptest.NewRequest(http.MethodGet, "/api/v1/auth/http/forward?decision=deny", nil)
    rec2 := httptest.NewRecorder()
    s.e.ServeHTTP(rec2, req2)
    if rec2.Code != http.StatusForbidden { t.Fatalf("want 403 got %d", rec2.Code) }
    if rec2.Header().Get("x-authz") != "deny" { t.Fatalf("missing deny header") }

    // Allow by bearer token
    req3 := httptest.NewRequest(http.MethodGet, "/api/v1/auth/http/forward", nil)
    req3.Header.Set("Authorization", "Bearer good")
    rec3 := httptest.NewRecorder()
    s.e.ServeHTTP(rec3, req3)
    if rec3.Code != http.StatusOK { t.Fatalf("want 200 got %d", rec3.Code) }

    var body map[string]any
    _ = json.Unmarshal(rec.Body.Bytes(), &body)
    if body["decision"] != "allow" { t.Fatalf("unexpected body: %s", rec.Body.String()) }
}

func TestHealth(t *testing.T) {
    s := New("good", http.StatusForbidden)
    req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/http/healthz", nil)
    rec := httptest.NewRecorder()
    s.e.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("want 200 got %d", rec.Code) }
}

func TestForward_ExactPrefix(t *testing.T) {
    s := New("good", http.StatusForbidden)
    req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/http/forward?decision=allow", nil)
    rec := httptest.NewRecorder()
    s.e.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("want 200 got %d", rec.Code) }
}

func TestGRPCHealthRoute(t *testing.T) {
    s := New("good", http.StatusForbidden)
    req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/grpc/healthz", nil)
    rec := httptest.NewRecorder()
    s.e.ServeHTTP(rec, req)
    if rec.Code != http.StatusOK { t.Fatalf("want 200 got %d", rec.Code) }
}

func TestForward_DenyWith401(t *testing.T) {
    s := New("good", http.StatusUnauthorized)
    req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/http/forward?decision=deny", nil)
    rec := httptest.NewRecorder()
    s.e.ServeHTTP(rec, req)
    if rec.Code != http.StatusUnauthorized { t.Fatalf("want 401 got %d", rec.Code) }
    if rec.Header().Get("x-authz") != "deny" { t.Fatalf("missing deny header") }
}
