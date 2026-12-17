package cmdservice

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
)

func TestNewClient(t *testing.T) {
	previousClient := client
	defer func() {
		Close()
		client = previousClient
	}()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()

		header := make([]byte, 3)
		if _, err := io.ReadFull(conn, header); err != nil {
			serverErr <- err
			return
		}
		if header[0] != 2 || binary.BigEndian.Uint16(header[1:]) != 5 {
			serverErr <- io.ErrUnexpectedEOF
			return
		}
		payload := make([]byte, 5)
		if _, err := io.ReadFull(conn, payload); err != nil {
			serverErr <- err
			return
		}
		if string(payload) != "hello" {
			serverErr <- io.ErrUnexpectedEOF
			return
		}

		response := []byte("world")
		var responseHeader [4]byte
		binary.BigEndian.PutUint32(responseHeader[:], uint32(len(response)))
		if err := writeFull(conn, responseHeader[:]); err != nil {
			serverErr <- err
			return
		}
		serverErr <- writeFull(conn, response)
	}()

	if err := NewClient("tcp", listener.Addr().String()); err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if err := ClientHandler(2, "hello"); err != nil {
		t.Fatalf("ClientHandler failed: %v", err)
	}
	response, err := Send("hello", []byte("hello"))
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if string(response) != "world" {
		t.Fatalf("response = %q, want %q", response, "world")
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("test server failed: %v", err)
	}
}
