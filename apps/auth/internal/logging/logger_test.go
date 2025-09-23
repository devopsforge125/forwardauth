package logging

import "testing"

func TestInit_JSONAndText(t *testing.T) {
    Init(true)
    L.Info("test-json", "k", "v")
    Init(false)
    L.Info("test-text", "k", "v")
}

