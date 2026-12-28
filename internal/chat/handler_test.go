package chat

import (
	"errors"
	"testing"
)

func TestBroadcast(t *testing.T) {
	h := NewHandler("Jo")
	if h.BroadcastText("x") == nil {
		t.Fatal("missing error")
	}
	var a, b string
	h.RegisterPeer("a", HubTransport{func(data []byte) error { a = string(data); h.UnregisterPeer("a"); return nil }})
	h.RegisterPeer("b", HubTransport{func(data []byte) error { b = string(data); return errors.New("offline") }})
	if h.BroadcastText("ok") == nil || a != b || a == "" {
		t.Fatal("delivery status or payload mismatch")
	}
}
