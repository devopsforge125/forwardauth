package auth

import (
    "net/http"
    "net/url"
    "testing"
)

func newReq(path, authz string, q url.Values) *http.Request {
    u := &url.URL{Path: path}
    if q != nil { u.RawQuery = q.Encode() }
    r := &http.Request{Header: http.Header{}, URL: u}
    if authz != "" { r.Header.Set("Authorization", authz) }
    return r
}

func TestDecide_PathAndQueryPrecedence(t *testing.T) {
    if d := Decide(newReq("/x/deny", "Bearer good", nil), "good"); d != Deny {
        t.Fatalf("want Deny on /deny got %v", d)
    }
    if d := Decide(newReq("/x/allow", "", nil), "good"); d != Allow {
        t.Fatalf("want Allow on /allow got %v", d)
    }
    q := url.Values{"decision": {"deny"}}
    if d := Decide(newReq("/", "Bearer good", q), "good"); d != Deny {
        t.Fatalf("query deny should win")
    }
}

func TestDecide_Bearer(t *testing.T) {
    if d := Decide(newReq("/", "Bearer good", nil), "good"); d != Allow {
        t.Fatalf("valid token should allow")
    }
    if d := Decide(newReq("/", "Bearer bad", nil), "good"); d != Deny {
        t.Fatalf("invalid token should deny")
    }
    if d := Decide(newReq("/", "", nil), "good"); d != Deny {
        t.Fatalf("missing token should deny")
    }
}

func TestDecide_CaseInsensitiveQueryAndScheme(t *testing.T) {
    q := url.Values{"decision": {"AlLoW"}}
    if d := Decide(newReq("/", "", q), "good"); d != Allow {
        t.Fatalf("query allow (mixed case) should allow")
    }
    if d := Decide(newReq("/", "Basic abc", nil), "good"); d != Deny {
        t.Fatalf("non-bearer scheme should deny")
    }
}
