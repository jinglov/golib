package cmdservice

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

func TestClientServerRoundTrip(t *testing.T) {
	previousServer := server
	previousClient := client
	defer func() {
		server = previousServer
		client = previousClient
	}()

	testServer := &cmdServer{handler: defaultServerHandler()}
	testServer.handler.Add(2, "echo", func(params []byte) []byte {
		return append([]byte("reply:"), params...)
	})
	server = testServer

	serverConn, clientConn := net.Pipe()
	ac := &accept{
		done:  make(chan struct{}),
		conn:  serverConn,
		chcmd: make(chan byte),
		chr:   make(chan []byte),
		chw:   make(chan []byte),
		chend: make(chan struct{}),
	}
	runDone := make(chan struct{})
	go func() {
		ac.run()
		close(runDone)
	}()
	client = &cmdClient{
		conn:    clientConn,
		isOpen:  true,
		handler: clientHandler{"echo": 2},
	}

	got, err := Send("echo", []byte("hello"))
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if string(got) != "reply:hello" {
		t.Fatalf("response = %q, want %q", got, "reply:hello")
	}
	Close()
	select {
	case <-runDone:
	case <-time.After(time.Second):
		t.Fatal("server did not stop after client close")
	}
}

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

func TestClientClosesConnectionForOversizedResponse(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer serverConn.Close()

	serverDone := make(chan error, 1)
	go func() {
		header := make([]byte, 3)
		if _, err := io.ReadFull(serverConn, header); err != nil {
			serverDone <- err
			return
		}
		var responseHeader [4]byte
		binary.BigEndian.PutUint32(responseHeader[:], uint32(maxResponseSize+1))
		serverDone <- writeFull(serverConn, responseHeader[:])
	}()

	c := &cmdClient{conn: clientConn, isOpen: true}
	if _, err := c.send(1, nil); err == nil {
		t.Fatal("expected oversized response error")
	}
	if c.isOpen {
		t.Fatal("client connection remained open after oversized response")
	}
	if err := <-serverDone; err != nil {
		t.Fatalf("test server failed: %v", err)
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
	done := make(chan struct{})
	ac := &accept{done: done, conn: serverConn, chw: make(chan []byte)}
	sendDone := make(chan struct{})
	go func() {
		ac.send()
		close(sendDone)
	}()
	go func() {
		ac.chw <- payload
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
	close(done)
	<-sendDone
}
