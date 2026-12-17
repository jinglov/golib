package cmdservice

import (
	"net"
	"testing"
	"time"
)

func TestRunExitsWhenIdlePeerDisconnects(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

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

	if err := clientConn.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-runDone:
	case <-time.After(time.Second):
		t.Fatal("空闲客户端断开后，run() 未能退出")
	}
}
