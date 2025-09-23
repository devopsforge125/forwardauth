package config

import "testing"

func TestAddrNormalize(t *testing.T) {
    if got := addr(":8080"); got != ":8080" { t.Fatalf("want :8080 got %s", got) }
    if got := addr("8080"); got != ":8080" { t.Fatalf("want :8080 got %s", got) }
    if got := addr("127.0.0.1:8080"); got != "127.0.0.1:8080" { t.Fatalf("host port not preserved") }
}

