package cmdservice

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
)

func TestClientReceivesResponseLargerThanUint16(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	payload := make([]byte, 100000)
	for i := range payload {
		payload[i] = byte(i % 251)
	}
	serverErr := make(chan error, 1)
	go func() {
		defer serverConn.Close()
		header := make([]byte, 3)
		if _, err := io.ReadFull(serverConn, header); err != nil {
			serverErr <- err
			return
		}
		requestLen := binary.BigEndian.Uint16(header[1:])
		request := make([]byte, int(requestLen))
		if _, err := io.ReadFull(serverConn, request); err != nil {
			serverErr <- err
			return
		}
		var responseHeader [4]byte
		binary.BigEndian.PutUint32(responseHeader[:], uint32(len(payload)))
		if err := writeFull(serverConn, responseHeader[:]); err != nil {
			serverErr <- err
			return
		}
		serverErr <- writeFull(serverConn, payload)
	}()

	got, err := (&cmdClient{conn: clientConn}).send(1, nil)
	if err != nil {
		t.Fatalf("send failed: %v", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("test server failed: %v", err)
	}
	if len(got) != len(payload) {
		t.Fatalf("response length = %d, want %d", len(got), len(payload))
	}
	for i := range payload {
		if got[i] != payload[i] {
			t.Fatalf("response differs at byte %d", i)
		}
	}
}

func TestServerSendsResponseLargerThanUint16(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

	payload := make([]byte, 100000)
	for i := range payload {
		payload[i] = byte((i * 7) % 251)
	}
	ac := &accept{conn: serverConn, chw: make(chan []byte)}
	sendDone := make(chan struct{})
	go func() {
		ac.send()
		close(sendDone)
	}()
	go func() {
		ac.chw <- payload
		ac.chw <- nil
	}()

	var header [4]byte
	if _, err := io.ReadFull(clientConn, header[:]); err != nil {
		t.Fatalf("read response header: %v", err)
	}
	length := binary.BigEndian.Uint32(header[:])
	if length != uint32(len(payload)) {
		t.Fatalf("response length = %d, want %d", length, len(payload))
	}
	got := make([]byte, int(length))
	if _, err := io.ReadFull(clientConn, got); err != nil {
		t.Fatalf("read response payload: %v", err)
	}
	for i := range payload {
		if got[i] != payload[i] {
			t.Fatalf("response differs at byte %d", i)
		}
	}
	<-sendDone
}
