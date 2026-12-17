package cmdservice

import "testing"

func TestNewService(t *testing.T) {
	previousServer := server
	defer func() { server = previousServer }()

	NewService("tcp", "127.0.0.1:0")
	if server == nil {
		t.Fatal("NewService did not initialize the server")
	}
	if err := ServerHandler(2, "hello", func(params []byte) []byte {
		return append([]byte("reply:"), params...)
	}); err != nil {
		t.Fatalf("ServerHandler failed: %v", err)
	}

	if err := ServerHandler(3, "nil", nil); err == nil {
		t.Fatal("ServerHandler accepted a nil handler")
	}

	handler, ok := server.handler[2]
	if !ok {
		t.Fatal("registered command ID not found")
	}
	if handler.name != "hello" {
		t.Fatalf("handler name = %q, want %q", handler.name, "hello")
	}
	if got := string(handler.handler([]byte("world"))); got != "reply:world" {
		t.Fatalf("handler response = %q, want %q", got, "reply:world")
	}
}
