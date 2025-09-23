package auth

import (
    "net/http"
    "strings"
)

type Decision int

const (
    Deny Decision = iota
    Allow
)

// Decide returns Allow or Deny based on URL path, query, and bearer token.
// Rules (first match wins):
// - if path contains "/deny" or query `decision=deny` → Deny
// - if path contains "/allow" or query `decision=allow` → Allow
// - if Authorization: Bearer <acceptToken> → Allow
// - otherwise Deny
func Decide(r *http.Request, acceptToken string) Decision {
    path := r.URL.Path
    q := r.URL.Query()
    if strings.Contains(path, "/deny") || strings.EqualFold(q.Get("decision"), "deny") {
        return Deny
    }
    if strings.Contains(path, "/allow") || strings.EqualFold(q.Get("decision"), "allow") {
        return Allow
    }
    token := bearer(r.Header.Get("Authorization"))
    if token != "" && token == acceptToken {
        return Allow
    }
    return Deny
}

func bearer(h string) string {
    if h == "" {
        return ""
    }
    parts := strings.SplitN(h, " ", 2)
    if len(parts) != 2 {
        return ""
    }
    if !strings.EqualFold(parts[0], "bearer") {
        return ""
    }
    return strings.TrimSpace(parts[1])
}

